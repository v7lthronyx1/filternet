package filternet

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

type SNIQuotaSample struct {
	Label   string  `json:"label"`
	IP      string  `json:"ip"`
	SNI     string  `json:"sni"`
	SmallOK bool    `json:"small_ok"`
	LargeOK bool    `json:"large_ok"`
	Outcome string  `json:"outcome"`
	SmallMs float64 `json:"small_ms,omitempty"`
	LargeMs float64 `json:"large_ms,omitempty"`
}

type QuotaReport struct {
	PostHandshakeQuota bool             `json:"post_handshake_quota"`
	QuotaCliffBytes    int              `json:"quota_cliff_bytes,omitempty"`
	SameIPSNIWhitelist bool             `json:"same_ip_sni_whitelist"`
	ECHOuterSNIBlocked bool             `json:"ech_outer_sni_blocked"`
	ASNBoundWhitelist  bool             `json:"asn_bound_whitelist"`
	ControlCFIP        string           `json:"control_cf_ip,omitempty"`
	SameIPAllowedSNIs  []string         `json:"same_ip_allowed_snis,omitempty"`
	SameIPBlockedSNIs  []string         `json:"same_ip_blocked_snis,omitempty"`
	QuotaTargets       []string         `json:"quota_targets,omitempty"`
	Samples            []SNIQuotaSample `json:"samples,omitempty"`
}

func probeSingleTLSHTTP(ctx context.Context, pn *ProbeNet, ip string, port int, sni string, padBytes int, timeout time.Duration) (bool, string, float64) {
	conn, _, err := pn.DialTCP(ctx, ip, port, timeout, true)
	if err != nil {
		if isTimeoutErr(err) {
			return false, "TCP_TIMEOUT", 0
		}
		if isConnReset(err) {
			return false, "TCP_RST_INJECTED", 0
		}
		if isConnRefusedErr(err) {
			return false, "TCP_REFUSED", 0
		}
		return false, "TCP_ERROR", 0
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	tc := tls.Client(conn, &tls.Config{
		ServerName:         sni,
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS12,
		NextProtos:         []string{"http/1.1"},
	})
	t0 := time.Now()
	hsCtx, cancel := context.WithTimeout(ctx, timeout)
	err = tc.HandshakeContext(hsCtx)
	cancel()
	if err != nil {
		if isConnReset(err) {
			return false, "TCP_RST_INJECTED", 0
		}
		if isTimeoutErr(err) {
			return false, "TLS_TIMEOUT", 0
		}
		return false, "TLS_ERROR", 0
	}
	req := fmt.Sprintf("GET / HTTP/1.1\r\nHost: %s\r\nUser-Agent: FilterNet/%s\r\nConnection: close\r\n", sni, Version)
	if padBytes > 0 {
		req += "X-Fn-Pad: " + strings.Repeat("a", padBytes) + "\r\n"
	}
	req += "\r\n"
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := io.WriteString(tc, req); err != nil {
		if isConnReset(err) {
			return false, "WRITE_RST", 0
		}
		if isTimeoutErr(err) {
			return false, "WRITE_TIMEOUT", 0
		}
		return false, "WRITE_ERROR", 0
	}
	buf := make([]byte, 256)
	n, rErr := tc.Read(buf)
	elapsed := round2(float64(time.Since(t0).Microseconds()) / 1000.0)
	if n > 0 {
		return true, "HTTP_OK", elapsed
	}
	if isConnReset(rErr) {
		return false, "POST_HS_RST", elapsed
	}
	if isTimeoutErr(rErr) {
		return false, "POST_HS_TIMEOUT", elapsed
	}
	return false, "POST_HS_EOF", elapsed
}

func ProbeTLSPayloadSizes(ctx context.Context, pn *ProbeNet, ip string, port int, sni string, largePadBytes int, timeout time.Duration) (bool, bool, string, float64, float64) {
	if largePadBytes <= 0 {
		largePadBytes = 6144
	}
	smallOK, smallOut, smallMs := probeSingleTLSHTTP(ctx, pn, ip, port, sni, 0, timeout)
	if !smallOK {
		return false, false, smallOut, smallMs, 0
	}
	largeOK, largeOut, largeMs := probeSingleTLSHTTP(ctx, pn, ip, port, sni, largePadBytes, timeout)
	if largeOK {
		return true, true, "LARGE_OK", smallMs, largeMs
	}
	if ctx.Err() == nil && (largeOut == "POST_HS_TIMEOUT" || largeOut == "POST_HS_RST" || largeOut == "WRITE_TIMEOUT" || largeOut == "WRITE_RST") {
		largeOK2, largeOut2, largeMs2 := probeSingleTLSHTTP(ctx, pn, ip, port, sni, largePadBytes, timeout)
		if largeOK2 {
			return true, true, "LARGE_OK", smallMs, largeMs2
		}
		if largeOut2 == "POST_HS_TIMEOUT" || largeOut2 == "POST_HS_RST" || largeOut2 == "WRITE_TIMEOUT" || largeOut2 == "WRITE_RST" {
			return true, false, "POST_HANDSHAKE_FROZEN", smallMs, largeMs2
		}
		return true, false, largeOut2, smallMs, largeMs2
	}
	return true, false, largeOut, smallMs, largeMs
}

func RunQuotaChecks(ctx context.Context, pn *ProbeNet, quick bool) *QuotaReport {
	budget := 16 * time.Second
	perProbe := 2800 * time.Millisecond
	if quick {
		budget = 10 * time.Second
		perProbe = 2200 * time.Millisecond
	}
	return runQuotaChecksWithTiming(ctx, pn, quick, budget, perProbe)
}

func runQuotaChecksWithTiming(ctx context.Context, pn *ProbeNet, quick bool, budget, perProbe time.Duration) *QuotaReport {
	qctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()

	rep := &QuotaReport{}
	var mu sync.Mutex
	addSample := func(s SNIQuotaSample) {
		mu.Lock()
		rep.Samples = append(rep.Samples, s)
		mu.Unlock()
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		cfIP := "162.159.140.220"
		if pn.CustomDialContext == nil {
			if resolved := ResolveDoHA(qctx, pn, "speed.cloudflare.com"); resolved != "" {
				cfIP = resolved
			}
		}
		rep.ControlCFIP = cfIP
		sOK, lOK, out, sMs, lMs := ProbeTLSPayloadSizes(qctx, pn, cfIP, 443, "speed.cloudflare.com", 6144, perProbe)
		addSample(SNIQuotaSample{Label: "cf_control", IP: cfIP, SNI: "speed.cloudflare.com", SmallOK: sOK, LargeOK: lOK, Outcome: out, SmallMs: sMs, LargeMs: lMs})
		if !(sOK && lOK) {
			return
		}
		allowed := []string{"speed.cloudflare.com"}
		blocked := []string{}
		echBlocked := false
		probes := []struct {
			label string
			sni   string
			isECH bool
			ctrl  bool
		}{
			{"cf_cdnjs_ctrl", "cdnjs.cloudflare.com", false, true},
			{"cf_ech", "cloudflare-ech.com", true, false},
			{"cf_workers", "workers.dev", false, false},
			{"cf_pages", "pages.dev", false, false},
		}
		var cwg sync.WaitGroup
		var cmu sync.Mutex
		for _, pr := range probes {
			cwg.Add(1)
			go func(pr struct {
				label string
				sni   string
				isECH bool
				ctrl  bool
			}) {
				defer cwg.Done()
				ps, pl, po, psm, plm := ProbeTLSPayloadSizes(qctx, pn, cfIP, 443, pr.sni, 6144, perProbe)
				addSample(SNIQuotaSample{Label: pr.label, IP: cfIP, SNI: pr.sni, SmallOK: ps, LargeOK: pl, Outcome: po, SmallMs: psm, LargeMs: plm})
				cmu.Lock()
				defer cmu.Unlock()
				if ps && pl {
					if pr.ctrl {
						allowed = append(allowed, pr.sni)
					}
				} else if !pr.ctrl && po != "TCP_REFUSED" && qctx.Err() == nil {
					blocked = append(blocked, pr.sni)
					if pr.isECH {
						echBlocked = true
					}
				}
			}(pr)
		}
		cwg.Wait()
		mu.Lock()
		rep.SameIPAllowedSNIs = allowed
		rep.SameIPBlockedSNIs = blocked
		rep.ECHOuterSNIBlocked = echBlocked
		rep.SameIPSNIWhitelist = len(blocked) >= 2
		mu.Unlock()
	}()

	hostingTargets := []struct {
		name string
		ip   string
		sni  string
	}{
		{"Hetzner", "78.46.170.2", "fsn1-speed.hetzner.com"},
	}
	if !quick {
		hostingTargets = append(hostingTargets, struct {
			name string
			ip   string
			sni  string
		}{"OVH", "141.95.207.211", "proof.ovh.net"})
	}

	var hetznerSmallOK bool
	var hmu sync.Mutex
	for _, ht := range hostingTargets {
		wg.Add(1)
		go func(ht struct {
			name string
			ip   string
			sni  string
		}) {
			defer wg.Done()
			sOK, lOK, out, sMs, lMs := ProbeTLSPayloadSizes(qctx, pn, ht.ip, 443, ht.sni, 6144, perProbe)
			addSample(SNIQuotaSample{Label: "quota_" + strings.ToLower(ht.name), IP: ht.ip, SNI: ht.sni, SmallOK: sOK, LargeOK: lOK, Outcome: out, SmallMs: sMs, LargeMs: lMs})
			if ht.name == "Hetzner" {
				hmu.Lock()
				hetznerSmallOK = sOK
				hmu.Unlock()
			}
			if sOK && !lOK && out == "POST_HANDSHAKE_FROZEN" {
				mu.Lock()
				rep.PostHandshakeQuota = true
				rep.QuotaCliffBytes = 1400
				rep.QuotaTargets = append(rep.QuotaTargets, ht.name)
				mu.Unlock()
			}
		}(ht)
	}
	wg.Wait()

	if !quick && qctx.Err() == nil && hetznerSmallOK {
		gIP := "142.251.147.7"
		if pn.CustomDialContext == nil {
			if resolved := ResolveDoHA(qctx, pn, "dl.google.com"); resolved != "" {
				gIP = resolved
			}
		}
		gs, gl, goOut, gsm, glm := ProbeTLSPayloadSizes(qctx, pn, gIP, 443, "dl.google.com", 6144, perProbe)
		addSample(SNIQuotaSample{Label: "google_ctrl", IP: gIP, SNI: "dl.google.com", SmallOK: gs, LargeOK: gl, Outcome: goOut, SmallMs: gsm, LargeMs: glm})
		if gs && gl {
			sp := RawTLSProbe(qctx, pn, "78.46.170.2", "www.google.com", "normal", 443, perProbe)
			spLargeOK := false
			spOut := sp.Outcome
			if sp.Outcome == "TLS_SERVER_HELLO" || strings.HasPrefix(sp.Outcome, "TLS_ALERT_") {
				spLargeOK, spOut, _ = probeSingleTLSHTTP(qctx, pn, "78.46.170.2", 443, "www.google.com", 6144, perProbe)
			}
			addSample(SNIQuotaSample{Label: "asn_spoof_google_on_hetzner", IP: "78.46.170.2", SNI: "www.google.com", SmallOK: sp.Outcome == "TLS_SERVER_HELLO", LargeOK: spLargeOK, Outcome: spOut})
			if sp.Outcome == "TCP_TIMEOUT" || sp.Outcome == "TCP_RST_INJECTED" || sp.Outcome == "TLS_TIMEOUT" || spOut == "POST_HS_TIMEOUT" || spOut == "POST_HS_RST" {
				rep.ASNBoundWhitelist = true
			}
		}
	}

	return rep
}
