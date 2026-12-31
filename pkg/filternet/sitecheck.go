package filternet

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	SiteOpen          = "OPEN"
	SiteSNIFiltered   = "SNI_FILTERED"
	SiteInjectedPage  = "INJECTED_PAGE"
	SiteTLSBlocked    = "TLS_BLOCKED"
	SiteUnreachable   = "IP_UNREACHABLE"
	SiteNoResponse    = "NO_RESPONSE"
	SiteDNSPoisoned   = "DNS_POISONED"
	SiteRefuses       = "SITE_REFUSES"
	SiteCertInvalid   = "CERT_INVALID"
	SiteNoAddress     = "NO_ADDRESS"
	SiteInvalidDomain = "INVALID_DOMAIN"
	SiteCanceled      = "CANCELED"
)

const (
	StepOK      = "ok"
	StepBlocked = "blocked"
	StepFailed  = "failed"
	StepSkipped = "skipped"
)

type SiteStep struct {
	Key     string  `json:"key"`
	State   string  `json:"state"`
	Ms      float64 `json:"ms,omitempty"`
	Outcome string  `json:"outcome,omitempty"`
}

type SiteCheckResult struct {
	Input          string     `json:"input"`
	Host           string     `json:"host"`
	Verdict        string     `json:"verdict"`
	DNSPoisoned    bool       `json:"dns_poisoned"`
	SystemIPs      []string   `json:"system_ips,omitempty"`
	SystemPoisoned bool       `json:"system_poisoned"`
	WireVerdict    string     `json:"wire_verdict,omitempty"`
	CleanIP        string     `json:"clean_ip,omitempty"`
	CleanIPSource  string     `json:"clean_ip_source,omitempty"`
	ControlOutcome string     `json:"control_outcome,omitempty"`
	WorkingModes   []string   `json:"working_modes,omitempty"`
	HTTPStatus     int        `json:"http_status,omitempty"`
	Steps          []SiteStep `json:"steps"`
	Err            string     `json:"err,omitempty"`
}

func NormalizeSiteHost(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("empty domain")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", errors.New("not a valid domain or URL")
	}
	host := strings.ToLower(strings.Trim(u.Hostname(), "."))
	if host == "" || len(host) > 253 || !strings.Contains(host, ".") {
		return "", errors.New("not a valid domain or URL")
	}
	if net.ParseIP(host) != nil {
		return "", errors.New("enter a domain name, not an IP address")
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", errors.New("not a valid domain or URL")
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return "", errors.New("use the ASCII (xn--) form of this domain")
			}
		}
	}
	return host, nil
}

func dnsAnswerPoisoned(verdict string) bool {
	return strings.HasPrefix(verdict, "SINKHOLE") ||
		strings.HasPrefix(verdict, "PRIVATE_HIJACK") ||
		strings.HasPrefix(verdict, "FORCED_SAFESEARCH")
}

func systemLookup(ctx context.Context, host string) []string {
	lctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(lctx, host)
	if err != nil {
		return nil
	}
	var out []string
	for _, a := range addrs {
		if v4 := a.IP.To4(); v4 != nil {
			out = append(out, v4.String())
		}
	}
	sort.Strings(out)
	return out
}

func tlsReachedServer(outcome string) bool {
	return outcome == "TLS_SERVER_HELLO" || strings.HasPrefix(outcome, "TLS_ALERT_")
}

func probeTLSTwice(ctx context.Context, pn *ProbeNet, ip, host, mode string) TLSResult {
	r := RawTLSProbe(ctx, pn, ip, host, mode, 443, 4*time.Second)
	if (r.Outcome == "TLS_TIMEOUT" || r.Outcome == "TCP_TIMEOUT") && ctx.Err() == nil {
		r = RawTLSProbe(ctx, pn, ip, host, mode, 443, 4*time.Second)
	}
	return r
}

var siteBypassModes = []string{"rec_split_5", "rec_split_2", "rec_split_10", "split_2b", "sni_upper_mixed", "sni_end_shift"}

func workingBypassModes(ctx context.Context, pn *ProbeNet, ip, host string) []string {
	ok := make([]bool, len(siteBypassModes))
	var wg sync.WaitGroup
	for i, mode := range siteBypassModes {
		wg.Add(1)
		go func(i int, mode string) {
			defer wg.Done()
			ok[i] = tlsReachedServer(RawTLSProbe(ctx, pn, ip, host, mode, 443, 5*time.Second).Outcome)
		}(i, mode)
	}
	wg.Wait()
	var out []string
	for i, mode := range siteBypassModes {
		if ok[i] {
			out = append(out, mode)
		}
	}
	return out
}

func classifySite(r *SiteCheckResult, tls TLSResult, controlReached bool, http HTTPFetchResult) string {
	if tls.TCPMs <= 0 && strings.HasPrefix(tls.Outcome, "TCP_") {
		return SiteUnreachable
	}
	if strings.HasPrefix(tls.Outcome, "RAW_HTTP_") {
		return SiteInjectedPage
	}
	if !tlsReachedServer(tls.Outcome) {
		if controlReached {
			return SiteSNIFiltered
		}
		return SiteTLSBlocked
	}
	low := strings.ToLower(http.Err)
	if strings.Contains(low, "x509") || strings.Contains(low, "certificate") {
		return SiteCertInvalid
	}
	if http.HTTPCode == 0 {
		return SiteNoResponse
	}
	if http.HTTPCode == 451 {
		return SiteRefuses
	}
	if http.HTTPCode == 403 {
		body := strings.ToLower(string(http.BodyPreview))
		if !strings.Contains(body, "just a moment") && !strings.Contains(body, "challenge-platform") {
			return SiteRefuses
		}
	}
	if r.DNSPoisoned {
		return SiteDNSPoisoned
	}
	return SiteOpen
}

func CheckSite(ctx context.Context, pn *ProbeNet, raw string) SiteCheckResult {
	res := SiteCheckResult{Input: strings.TrimSpace(raw)}
	host, err := NormalizeSiteHost(raw)
	if err != nil {
		res.Verdict = SiteInvalidDomain
		res.Err = err.Error()
		return res
	}
	res.Host = host

	var wire DNSResult
	var clean string
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); res.SystemIPs = systemLookup(ctx, host) }()
	go func() {
		defer wg.Done()
		wire = QueryDNSRaw(ctx, pn, "8.8.4.4", host, 1, 53, "udp", 3500*time.Millisecond)
	}()
	go func() { defer wg.Done(); clean = ResolveDoHA(ctx, pn, host) }()
	wg.Wait()

	res.WireVerdict = wire.Verdict
	res.DNSPoisoned = dnsAnswerPoisoned(wire.Verdict)
	if len(res.SystemIPs) > 0 {
		res.SystemPoisoned = dnsAnswerPoisoned(ClassifyDNSVerdict(DNSResult{OK: true, QType: 1, IPs: res.SystemIPs}))
	}
	res.DNSPoisoned = res.DNSPoisoned || res.SystemPoisoned

	switch {
	case clean != "" && !dnsAnswerPoisoned(ClassifyDNSVerdict(DNSResult{OK: true, QType: 1, IPs: []string{clean}})):
		res.CleanIP, res.CleanIPSource = clean, "doh"
	case len(res.SystemIPs) > 0 && !res.SystemPoisoned:
		res.CleanIP, res.CleanIPSource = res.SystemIPs[0], "system"
	case len(wire.IPs) > 0 && !dnsAnswerPoisoned(wire.Verdict):
		res.CleanIP, res.CleanIPSource = wire.IPs[0], "udp53"
	}

	dnsStep := SiteStep{Key: "dns", State: StepOK, Ms: wire.RTTMs, Outcome: wire.Verdict}
	if res.DNSPoisoned {
		dnsStep.State = StepBlocked
	} else if res.CleanIP == "" {
		dnsStep.State = StepFailed
	}
	res.Steps = []SiteStep{dnsStep, {Key: "tcp", State: StepSkipped}, {Key: "tls", State: StepSkipped}, {Key: "http", State: StepSkipped}}
	if ctx.Err() != nil {
		res.Verdict = SiteCanceled
		return res
	}
	if res.CleanIP == "" {
		res.Verdict = SiteNoAddress
		if res.DNSPoisoned {
			res.Verdict = SiteDNSPoisoned
		}
		return res
	}

	tls := probeTLSTwice(ctx, pn, res.CleanIP, host, "normal")
	var httpRes HTTPFetchResult
	controlReached := false
	if tls.TCPMs <= 0 {
		res.Steps[1] = SiteStep{Key: "tcp", State: StepFailed, Outcome: tls.Outcome}
	} else {
		res.Steps[1] = SiteStep{Key: "tcp", State: StepOK, Ms: tls.TCPMs}
		if tlsReachedServer(tls.Outcome) {
			res.Steps[2] = SiteStep{Key: "tls", State: StepOK, Ms: tls.TLSMs, Outcome: tls.Outcome}
			httpRes = pn.FetchHTTPPinnedH2(ctx, res.CleanIP, host, "/", 443, true, false, http.MethodGet, nil, nil, 4096, 7*time.Second)
			res.HTTPStatus = httpRes.HTTPCode
			st := SiteStep{Key: "http", State: StepOK, Ms: httpRes.ElapsedMs, Outcome: httpRes.Err}
			if httpRes.HTTPCode == 0 || httpRes.HTTPCode == 403 || httpRes.HTTPCode == 451 {
				st.State = StepFailed
			}
			res.Steps[3] = st
		} else {
			res.Steps[2] = SiteStep{Key: "tls", State: StepBlocked, Ms: tls.TLSMs, Outcome: tls.Outcome}
			ctrl := RawTLSProbe(ctx, pn, res.CleanIP, host, "clean_sni_reality", 443, 4*time.Second)
			res.ControlOutcome = ctrl.Outcome
			controlReached = tlsReachedServer(ctrl.Outcome) && host != "cloudflare.com"
			res.WorkingModes = workingBypassModes(ctx, pn, res.CleanIP, host)
			controlReached = controlReached || len(res.WorkingModes) > 0
		}
	}
	if ctx.Err() != nil {
		res.Verdict = SiteCanceled
		return res
	}
	res.Verdict = classifySite(&res, tls, controlReached, httpRes)
	return res
}

func CheckSites(ctx context.Context, pn *ProbeNet, raws []string, onResult func(int, SiteCheckResult)) []SiteCheckResult {
	out := make([]SiteCheckResult, len(raws))
	sem := make(chan struct{}, 4)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i, raw := range raws {
		wg.Add(1)
		go func(i int, raw string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			r := CheckSite(ctx, pn, raw)
			mu.Lock()
			defer mu.Unlock()
			out[i] = r
			if onResult != nil {
				onResult(i, r)
			}
		}(i, raw)
	}
	wg.Wait()
	return out
}
