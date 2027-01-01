package filternet

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	PathOpen         = "OPEN"
	PathFlowCutoff   = "FLOW_CUTOFF"
	PathFlowSlowed   = "FLOW_SLOWED"
	PathIPGreylisted = "IP_GREYLISTED"
	PathIPBlocked    = "IP_BLOCKED"
	PathNameFiltered = "NAME_FILTERED"
	PathUnclear      = "UNCLEAR"
	PathNotFinished  = "NOT_FINISHED"
)

const (
	ClassCDN     = "cdn"
	ClassHosting = "hosting"
)

const (
	flowTargetBytes  = 96 * 1024
	flowBurstBytes   = 16 * 1024
	flowMaxCutoff    = 90 * 1024
	flowPayloadBytes = 1400
	flowSlowKBps     = 24.0
)

type ProviderPath struct {
	Provider       string  `json:"provider"`
	Class          string  `json:"class"`
	Host           string  `json:"host"`
	IP             string  `json:"ip"`
	Status         string  `json:"status"`
	TCPMs          float64 `json:"tcp_ms,omitempty"`
	TLSMs          float64 `json:"tls_ms,omitempty"`
	Outcome        string  `json:"outcome,omitempty"`
	NeutralOutcome string  `json:"neutral_outcome,omitempty"`
	WireBytes      int64   `json:"wire_bytes,omitempty"`
	StoppedAtBytes int64   `json:"stopped_at_bytes,omitempty"`
	StoppedPackets int     `json:"stopped_at_packets,omitempty"`
	StoppedHow     string  `json:"stopped_how,omitempty"`
	RestKBps       float64 `json:"rest_kbps,omitempty"`
	Confirmed      bool    `json:"confirmed,omitempty"`
	burstRatio     float64
}

type providerTarget struct {
	name     string
	class    string
	host     string
	fallback string
	path     string
	port     int
}

var providerTargets = []providerTarget{
	{"Cloudflare", ClassCDN, "speed.cloudflare.com", "162.159.140.220", "/__down?bytes=131072", 443},
	{"Google", ClassCDN, "dl.google.com", "142.251.147.7", "/linux/direct/google-chrome-stable_current_amd64.deb", 443},
	{"Akamai", ClassCDN, "ajax.aspnetcdn.com", "23.213.202.139", "/ajax/jquery/jquery-3.6.0.js", 443},
	{"Amazon CloudFront", ClassCDN, "awscli.amazonaws.com", "13.226.94.98", "/awscli-exe-linux-x86_64.zip", 443},
	{"Hetzner", ClassHosting, "fsn1-speed.hetzner.com", "78.46.170.2", "/100MB.bin", 443},
	{"Vultr", ClassHosting, "fra-de-ping.vultr.com", "108.61.210.117", "/vultr.com.100MB.bin", 443},
	{"OVH", ClassHosting, "proof.ovh.net", "141.95.207.211", "/files/1Mb.dat", 443},
	{"Linode", ClassHosting, "speedtest.frankfurt.linode.com", "139.162.130.8", "/100MB-frankfurt.bin", 443},
	{"Leaseweb", ClassHosting, "mirror.leaseweb.com", "207.244.94.80", "/debian/ls-lR.gz", 443},
	{"DataPacket", ClassHosting, "fra.download.datapacket.com", "79.127.216.203", "/10mb.bin", 443},
}

type meteredConn struct {
	net.Conn
	idle  time.Duration
	until time.Time
	read  int64
	marks []flowMark
}

type flowMark struct {
	at    time.Time
	total int64
}

func (c *meteredConn) Read(p []byte) (int, error) {
	limit := time.Now().Add(c.idle)
	if !c.until.IsZero() && limit.After(c.until) {
		limit = c.until
	}
	_ = c.Conn.SetReadDeadline(limit)
	n, err := c.Conn.Read(p)
	if n > 0 {
		c.read += int64(n)
		c.marks = append(c.marks, flowMark{time.Now(), c.read})
	}
	return n, err
}

type flowSample struct {
	tcpMs    float64
	tlsMs    float64
	outcome  string
	status   int
	wire     int64
	body     int64
	complete bool
	stopped  string
	expired  bool
	restKBps float64
	ratio    float64
}

func classifyFlowErr(err error) string {
	if isConnReset(err) {
		return "reset"
	}
	if isTimeoutErr(err) || errors.Is(err, context.DeadlineExceeded) {
		return "silent"
	}
	return "closed"
}

func flowRates(marks []flowMark, headBytes int64) (float64, float64) {
	if len(marks) < 2 {
		return 0, 0
	}
	var start flowMark
	found := false
	for _, m := range marks {
		if m.total >= headBytes {
			start = m
			found = true
			break
		}
	}
	if !found {
		return 0, 0
	}
	last := marks[len(marks)-1]
	var burst flowMark
	for _, m := range marks {
		if m.total >= start.total+flowBurstBytes {
			burst = m
			break
		}
	}
	if burst.total == 0 || last.total <= burst.total {
		return 0, 0
	}
	kbps := func(a, b flowMark) float64 {
		sec := b.at.Sub(a.at).Seconds()
		if sec < 0.005 {
			sec = 0.005
		}
		return float64(b.total-a.total) / 1024 / sec
	}
	first, rest := kbps(start, burst), kbps(burst, last)
	if rest <= 0 {
		return 0, 0
	}
	return round2(rest), round2(first / rest)
}

func fetchFlow(ctx context.Context, pn *ProbeNet, t providerTarget, ip string, want int64, idle time.Duration) flowSample {
	var s flowSample
	conn, tcpMs, err := pn.DialTCP(ctx, ip, t.port, idle, true)
	if err != nil {
		s.outcome = "TCP_ERROR"
		if isTimeoutErr(err) {
			s.outcome = "TCP_TIMEOUT"
		} else if isConnReset(err) {
			s.outcome = "TCP_RST_INJECTED"
		} else if isConnRefusedErr(err) {
			s.outcome = "TCP_REFUSED"
		}
		s.expired = ctx.Err() != nil
		return s
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Now()) })
	defer stop()
	s.tcpMs = tcpMs
	mc := &meteredConn{Conn: conn, idle: idle}
	if d, ok := ctx.Deadline(); ok {
		mc.until = d
	}
	_ = conn.SetWriteDeadline(time.Now().Add(idle))
	tc := tls.Client(mc, &tls.Config{ServerName: t.host, InsecureSkipVerify: true, MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}})
	t0 := time.Now()
	hsCtx, cancel := context.WithTimeout(ctx, idle)
	err = tc.HandshakeContext(hsCtx)
	cancel()
	s.tlsMs = round2(float64(time.Since(t0).Microseconds()) / 1000.0)
	s.wire = mc.read
	if err != nil {
		s.expired = ctx.Err() != nil
		var alert tls.AlertError
		var rec tls.RecordHeaderError
		switch {
		case errors.As(err, &rec):
			s.outcome = "RAW_NON_TLS"
		case errors.As(err, &alert) || strings.Contains(err.Error(), "remote error"):
			s.outcome = "TLS_ALERT"
		case classifyFlowErr(err) == "reset":
			s.outcome = "TCP_RST_INJECTED"
		case classifyFlowErr(err) == "silent":
			s.outcome = "TLS_TIMEOUT"
		default:
			s.outcome = "EOF_CLOSE"
		}
		return s
	}
	s.outcome = "TLS_OK"
	head := mc.read
	_ = conn.SetWriteDeadline(time.Now().Add(idle))
	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nUser-Agent: FilterNet/%s\r\nAccept: */*\r\nAccept-Encoding: identity\r\nRange: bytes=0-%d\r\nConnection: close\r\n\r\n", t.path, t.host, Version, want-1)
	if _, err := io.WriteString(tc, req); err != nil {
		s.stopped = classifyFlowErr(err)
		s.expired = ctx.Err() != nil
		return s
	}
	buf := make([]byte, 16*1024)
	var preview []byte
	bodyStart, length := -1, int64(-1)
	var got int64
	for {
		n, rErr := tc.Read(buf)
		if n > 0 {
			got += int64(n)
			if bodyStart < 0 {
				preview = append(preview, buf[:n]...)
				if i := bytes.Index(preview, []byte("\r\n\r\n")); i >= 0 {
					bodyStart = i + 4
					s.status, length = parseHTTPHead(string(preview[:i]))
				}
			}
			if bodyStart >= 0 {
				s.body = got - int64(bodyStart)
			}
		}
		s.wire = mc.read
		if s.body >= want || (length >= 0 && s.body >= length) {
			s.complete = true
			break
		}
		if rErr != nil {
			if errors.Is(rErr, io.EOF) && bodyStart >= 0 && length < 0 {
				s.complete = true
				break
			}
			s.stopped = classifyFlowErr(rErr)
			s.expired = ctx.Err() != nil
			break
		}
	}
	s.restKBps, s.ratio = flowRates(mc.marks, head+1)
	return s
}

func parseHTTPHead(head string) (int, int64) {
	lines := strings.Split(head, "\r\n")
	status, length := 0, int64(-1)
	if parts := strings.SplitN(lines[0], " ", 3); len(parts) >= 2 {
		status, _ = strconv.Atoi(parts[1])
	}
	for _, l := range lines[1:] {
		k, v, ok := strings.Cut(l, ":")
		if ok && strings.EqualFold(strings.TrimSpace(k), "Content-Length") {
			if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				length = n
			}
		}
	}
	return status, length
}

func cutoffSample(s flowSample) bool {
	return !s.complete && !s.expired && s.outcome == "TLS_OK" &&
		(s.stopped == "silent" || s.stopped == "reset") && s.wire < flowMaxCutoff
}

func sameCutoff(a, b int64) bool {
	lo, hi := a, b
	if lo > hi {
		lo, hi = hi, lo
	}
	return hi-lo <= 12*1024 || float64(hi) <= float64(lo)*2
}

func packetsFor(n int64) int {
	return int((n + flowPayloadBytes - 1) / flowPayloadBytes)
}

func probeProviderPath(ctx context.Context, pn *ProbeNet, t providerTarget, ip string, idle time.Duration) ProviderPath {
	res := ProviderPath{Provider: t.name, Class: t.class, Host: t.host, IP: ip}
	take := func(s flowSample) {
		res.TCPMs, res.TLSMs, res.Outcome, res.WireBytes, res.RestKBps, res.burstRatio = s.tcpMs, s.tlsMs, s.outcome, s.wire, s.restKBps, s.ratio
	}
	first := fetchFlow(ctx, pn, t, ip, flowTargetBytes, idle)
	if first.outcome != "TLS_OK" && !first.expired {
		if again := fetchFlow(ctx, pn, t, ip, flowTargetBytes, idle); !again.expired {
			first = again
		}
	}
	take(first)
	if first.expired {
		res.Status = PathNotFinished
		return res
	}
	if first.tcpMs <= 0 && strings.HasPrefix(first.outcome, "TCP_") {
		res.Status = PathIPBlocked
		if first.outcome == "TCP_REFUSED" || first.outcome == "TCP_ERROR" {
			res.Status = PathUnclear
		}
		return res
	}
	if first.outcome != "TLS_OK" {
		neutral := RawTLSProbe(ctx, pn, ip, t.host, "clean_sni_reality", t.port, idle)
		res.NeutralOutcome = neutral.Outcome
		switch {
		case ctx.Err() != nil:
			res.Status = PathNotFinished
		case tlsReachedServer(neutral.Outcome):
			res.Status = PathNameFiltered
			if first.outcome == "TLS_ALERT" || first.outcome == "EOF_CLOSE" {
				res.Status = PathUnclear
			}
		case first.outcome == "TLS_TIMEOUT" || first.outcome == "TCP_RST_INJECTED":
			res.Status = PathIPGreylisted
			res.Confirmed = true
		default:
			res.Status = PathUnclear
		}
		return res
	}
	if first.complete {
		res.Status = PathOpen
		if first.status != 200 && first.status != 206 {
			res.Status = PathUnclear
			res.Outcome = fmt.Sprintf("HTTP_%d", first.status)
		}
		return res
	}
	if !cutoffSample(first) {
		res.Status = PathUnclear
		res.Outcome = "CLOSED_EARLY"
		return res
	}
	res.StoppedAtBytes, res.StoppedPackets, res.StoppedHow = first.wire, packetsFor(first.wire), first.stopped
	var second, small flowSample
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); second = fetchFlow(ctx, pn, t, ip, flowTargetBytes, idle) }()
	go func() { defer wg.Done(); small = fetchFlow(ctx, pn, t, ip, 1024, idle) }()
	wg.Wait()
	switch {
	case second.expired || small.expired:
		res.Status = PathNotFinished
	case second.complete:
		take(second)
		res.Status = PathOpen
		res.StoppedAtBytes, res.StoppedPackets, res.StoppedHow = 0, 0, ""
	case cutoffSample(second) && sameCutoff(first.wire, second.wire) && small.complete:
		res.Status = PathFlowCutoff
		res.Confirmed = true
		if second.wire < first.wire {
			res.StoppedAtBytes, res.StoppedPackets = second.wire, packetsFor(second.wire)
		}
	default:
		res.Status = PathUnclear
	}
	return res
}

func markSlowPaths(ctx context.Context, pn *ProbeNet, paths []ProviderPath, targets []providerTarget, idle time.Duration) {
	best := 0.0
	for _, p := range paths {
		if p.Status == PathOpen && p.RestKBps > best {
			best = p.RestKBps
		}
	}
	slow := func(rest, ratio float64) bool {
		return rest > 0 && rest < flowSlowKBps && rest*5 < best && ratio >= 4
	}
	var wg sync.WaitGroup
	for i := range paths {
		if paths[i].Status != PathOpen || !slow(paths[i].RestKBps, paths[i].burstRatio) {
			continue
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			again := fetchFlow(ctx, pn, targets[i], paths[i].IP, flowTargetBytes, idle)
			if again.complete && slow(again.restKBps, again.ratio) {
				paths[i].Status, paths[i].Confirmed = PathFlowSlowed, true
			}
		}(i)
	}
	wg.Wait()
}

func runProviderPaths(ctx context.Context, pn *ProbeNet, targets []providerTarget, ips []string, idle time.Duration) []ProviderPath {
	out := make([]ProviderPath, len(targets))
	sem := make(chan struct{}, 7)
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func(i int, t providerTarget) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				out[i] = ProviderPath{Provider: t.name, Class: t.class, Host: t.host, IP: ips[i], Status: PathNotFinished}
				return
			}
			out[i] = probeProviderPath(ctx, pn, t, ips[i], idle)
		}(i, t)
	}
	wg.Wait()
	markSlowPaths(ctx, pn, out, targets, idle)
	return out
}

func resolveProviders(ctx context.Context, pn *ProbeNet, targets []providerTarget) []string {
	rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	clean := func(ip string) bool {
		return ip != "" && !dnsAnswerPoisoned(ClassifyDNSVerdict(DNSResult{OK: true, QType: 1, IPs: []string{ip}}))
	}
	out := make([]string, len(targets))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func(i int, t providerTarget) {
			defer wg.Done()
			out[i] = t.fallback
			if ip := ResolveDoHA(rctx, pn, t.host); clean(ip) {
				out[i] = ip
				return
			}
			if ips := systemLookup(ctx, t.host); len(ips) > 0 && clean(ips[0]) {
				out[i] = ips[0]
			}
		}(i, t)
	}
	wg.Wait()
	return out
}

func DetectTunnel(ctx context.Context, pn *ProbeNet) bool {
	found := make(chan bool, 4)
	for _, ip := range []string{"192.0.2.1", "198.51.100.7", "203.0.113.9"} {
		go func(ip string) {
			conn, _, err := pn.DialTCP(ctx, ip, 443, 3*time.Second, true)
			if err == nil {
				_ = conn.Close()
			}
			found <- err == nil
		}(ip)
	}
	go func() {
		conn, _, err := pn.DialTCP(ctx, "78.46.170.2", 443, 4*time.Second, true)
		if err != nil {
			found <- false
			return
		}
		defer conn.Close()
		tctx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		found <- tls.Client(conn, &tls.Config{ServerName: "cloudflare.com", MinVersion: tls.VersionTLS12}).HandshakeContext(tctx) == nil
	}()
	hit := false
	for i := 0; i < 4; i++ {
		if <-found {
			hit = true
		}
	}
	return hit
}
