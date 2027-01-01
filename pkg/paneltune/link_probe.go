package paneltune

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

const (
	LinkOK            = "ok"
	LinkLossy         = "lossy"
	LinkNeedsFragment = "needs_fragment"
	LinkQuotaFrozen   = "quota_frozen"
	LinkTLSBlocked    = "tls_blocked"
	LinkTimeout       = "timeout"
	LinkRefused       = "refused"
	LinkUnresolved    = "unresolved"
	LinkQUICAnswered  = "quic_ok"
	LinkQUICSilent    = "quic_silent"
	LinkUntestable    = "untestable"
	LinkInvalid       = "invalid"
)

const MaxProbeLinks = 60

type LinkEndpoint struct {
	Name      string `json:"name"`
	Protocol  string `json:"protocol"`
	Transport string `json:"transport,omitempty"`
	Security  string `json:"security,omitempty"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	SNI       string `json:"sni,omitempty"`
	UDP       bool   `json:"udp"`
	obfs      bool
}

type LinkProbeResult struct {
	LinkEndpoint
	Index      int     `json:"index"`
	Status     string  `json:"status"`
	TCPMs      float64 `json:"tcp_ms,omitempty"`
	JitterMs   float64 `json:"jitter_ms,omitempty"`
	LossPct    float64 `json:"loss_pct"`
	TLSMs      float64 `json:"tls_ms,omitempty"`
	TLSOutcome string  `json:"tls_outcome,omitempty"`
}

func decodeAnyBase64(s string) ([]byte, bool) {
	s = strings.TrimSpace(s)
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if out, err := enc.DecodeString(s); err == nil {
			return out, true
		}
	}
	return nil, false
}

func parseVMessEndpoint(raw string) (LinkEndpoint, error) {
	dec, ok := decodeAnyBase64(raw[len("vmess://"):])
	if !ok {
		return LinkEndpoint{}, fmt.Errorf("vmess link is not valid base64")
	}
	var obj map[string]any
	if err := json.Unmarshal(dec, &obj); err != nil {
		return LinkEndpoint{}, fmt.Errorf("vmess link does not contain JSON")
	}
	str := func(k string) string {
		if v, ok := obj[k]; ok && v != nil {
			return strings.TrimSpace(fmt.Sprint(v))
		}
		return ""
	}
	port, _ := strconv.Atoi(str("port"))
	ep := LinkEndpoint{
		Name:      str("ps"),
		Protocol:  "vmess",
		Transport: nonEmptyStr(str("net"), "tcp"),
		Security:  str("tls"),
		Host:      str("add"),
		Port:      port,
		SNI:       nonEmptyStr(str("sni"), str("host")),
	}
	if ep.Transport == "kcp" || ep.Transport == "quic" {
		ep.UDP = true
	}
	return ep, nil
}

func ParseLinkEndpoint(raw string) (LinkEndpoint, error) {
	raw = strings.TrimSpace(raw)
	low := strings.ToLower(raw)
	var ep LinkEndpoint
	if strings.HasPrefix(low, "vmess://") {
		var err error
		if ep, err = parseVMessEndpoint(raw); err != nil {
			return ep, err
		}
	} else {
		u, err := url.Parse(raw)
		if err != nil {
			return ep, fmt.Errorf("link cannot be parsed")
		}
		scheme := strings.ToLower(u.Scheme)
		if scheme == "ss" && u.Port() == "" {
			body := strings.SplitN(raw[len("ss://"):], "#", 2)[0]
			if dec, ok := decodeAnyBase64(body); ok {
				if lu, lErr := url.Parse("ss://" + string(dec)); lErr == nil {
					lu.Fragment = u.Fragment
					u = lu
				}
			}
		}
		q := u.Query()
		ep = LinkEndpoint{
			Name:      u.Fragment,
			Protocol:  scheme,
			Transport: strings.ToLower(q.Get("type")),
			Security:  strings.ToLower(q.Get("security")),
			Host:      u.Hostname(),
			SNI:       nonEmptyStr(q.Get("sni"), q.Get("peer")),
			obfs:      q.Get("obfs") != "",
		}
		ep.Port, _ = strconv.Atoi(u.Port())
		switch scheme {
		case "vless":
			if ep.Transport == "" {
				ep.Transport = "tcp"
			}
		case "trojan":
			ep.Transport = nonEmptyStr(ep.Transport, "tcp")
			ep.Security = nonEmptyStr(ep.Security, "tls")
		case "hy2", "hysteria2", "tuic":
			ep.UDP, ep.Transport, ep.Security = true, "quic", "tls"
		case "wireguard":
			ep.UDP, ep.Transport, ep.Security = true, "udp", ""
		case "ss":
			ep.Transport = "tcp"
		default:
			return ep, fmt.Errorf("unsupported link type %q", scheme)
		}
		if ep.Transport == "kcp" || ep.Transport == "quic" {
			ep.UDP = true
		}
	}
	if ep.Port == 0 && ep.Security != "" {
		ep.Port = 443
	}
	if ep.Host == "" || ep.Port < 1 || ep.Port > 65535 {
		return ep, fmt.Errorf("link has no server address or port")
	}
	return ep, nil
}

func resolveLinkHost(ctx context.Context, pn *filternet.ProbeNet, host string) string {
	if ip := net.ParseIP(host); ip != nil {
		if v4 := ip.To4(); v4 != nil {
			return v4.String()
		}
		return ip.String()
	}
	if ip := filternet.ResolveDoHA(ctx, pn, host); ip != "" {
		return ip
	}
	lctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupIPAddr(lctx, host)
	if err != nil {
		return ""
	}
	var v6 string
	for _, a := range addrs {
		if v4 := a.IP.To4(); v4 != nil && !v4.IsPrivate() && !v4.IsLoopback() {
			return v4.String()
		}
		if v6 == "" && a.IP.To4() == nil && !a.IP.IsLoopback() && !a.IP.IsLinkLocalUnicast() && !a.IP.IsPrivate() {
			v6 = a.IP.String()
		}
	}
	return v6
}

func tlsAnswered(outcome string) bool {
	return outcome == "TLS_SERVER_HELLO" || strings.HasPrefix(outcome, "TLS_ALERT_")
}

func probeLink(ctx context.Context, pn *filternet.ProbeNet, idx int, raw string) LinkProbeResult {
	ep, err := ParseLinkEndpoint(raw)
	res := LinkProbeResult{LinkEndpoint: ep, Index: idx}
	if err != nil {
		res.Status = LinkInvalid
		return res
	}
	if ep.Protocol == "wireguard" || (ep.UDP && (ep.obfs || ep.Transport == "kcp")) {
		res.Status = LinkUntestable
		return res
	}
	ip := resolveLinkHost(ctx, pn, ep.Host)
	if ip == "" {
		res.Status = LinkUnresolved
		return res
	}
	sni := nonEmptyStr(ep.SNI, ep.Host)
	if ep.UDP {
		q := filternet.QUICUDPProbe(ctx, pn, ip, sni, "h3", ep.Port, 3*time.Second)
		res.Status = LinkQUICSilent
		if q.OK {
			res.Status = LinkQUICAnswered
			res.TCPMs = q.RTTMs
		}
		return res
	}

	burst := filternet.MeasureTCPBurst(ctx, pn, ep.Name, ip, ep.Port, 4, 2500*time.Millisecond, false)
	res.TCPMs, res.JitterMs, res.LossPct = burst.MedianMs, burst.JitterMs, burst.LossPct
	if !burst.OK {
		res.Status = LinkTimeout
		if burst.Err == "CONN_REFUSED" {
			res.Status = LinkRefused
		}
		return res
	}
	res.Status = LinkOK
	if ep.Security == "tls" || ep.Security == "reality" {
		t := filternet.RawTLSProbe(ctx, pn, ip, sni, "normal", ep.Port, 4*time.Second)
		if !tlsAnswered(t.Outcome) && ctx.Err() == nil {
			t = filternet.RawTLSProbe(ctx, pn, ip, sni, "normal", ep.Port, 4*time.Second)
		}
		res.TLSMs, res.TLSOutcome = t.TLSMs, t.Outcome
		if !tlsAnswered(t.Outcome) {
			res.Status = LinkTLSBlocked
			if f := filternet.RawTLSProbe(ctx, pn, ip, sni, "rec_split_5", ep.Port, 5*time.Second); tlsAnswered(f.Outcome) {
				res.Status = LinkNeedsFragment
				res.TLSMs = f.TLSMs
			}
			return res
		}
		smallOK, largeOK, qOut, _, _ := filternet.ProbeTLSPayloadSizes(ctx, pn, ip, ep.Port, sni, 6144, 2500*time.Millisecond)
		if smallOK && !largeOK && qOut == "POST_HANDSHAKE_FROZEN" {
			res.Status = LinkQuotaFrozen
			res.TLSOutcome = qOut
			return res
		}
	}
	if burst.LossPct > 0 {
		res.Status = LinkLossy
	}
	return res
}

func ProbeLinks(ctx context.Context, pn *filternet.ProbeNet, links []string, onResult func(LinkProbeResult)) []LinkProbeResult {
	if len(links) > MaxProbeLinks {
		links = links[:MaxProbeLinks]
	}
	out := make([]LinkProbeResult, len(links))
	sem := make(chan struct{}, 8)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i, l := range links {
		wg.Add(1)
		go func(i int, l string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			r := probeLink(ctx, pn, i, l)
			mu.Lock()
			defer mu.Unlock()
			out[i] = r
			if onResult != nil && ctx.Err() == nil {
				onResult(r)
			}
		}(i, l)
	}
	wg.Wait()
	return out
}

func ExtractLinks(input string) []string {
	raw := strings.TrimSpace(input)
	if decoded, ok := tryDecodeBase64Sub(raw); ok {
		raw = decoded
	}
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if l := strings.TrimSpace(line); isProxyLink(l) {
			out = append(out, l)
		}
	}
	return out
}

func LoadLinks(ctx context.Context, input string, insecureTLS bool) ([]string, error) {
	raw := strings.TrimSpace(input)
	if (strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://")) && !strings.Contains(raw, "\n") {
		body, err := fetchSubURL(ctx, raw, insecureTLS)
		if err != nil {
			return nil, err
		}
		raw = body
	}
	links := ExtractLinks(raw)
	if len(links) == 0 {
		return nil, fmt.Errorf("no supported proxy links found")
	}
	return links, nil
}
