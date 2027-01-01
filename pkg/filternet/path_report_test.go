package filternet

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type blackholeConn struct {
	net.Conn
	limit   int64
	written int64
	pause   time.Duration
}

func (c *blackholeConn) Write(p []byte) (int, error) {
	if c.limit > 0 && c.written >= c.limit {
		return len(p), nil
	}
	if c.pause > 0 && c.written > 24*1024 {
		time.Sleep(c.pause)
	}
	c.written += int64(len(p))
	return c.Conn.Write(p)
}

type fakeProvider struct {
	cutAfter  int64
	cutTimes  int32
	silent    bool
	blockName string
	pause     time.Duration
	refuse    bool
	seen      atomic.Int32
}

func (f *fakeProvider) serve(conn net.Conn, cert tls.Certificate) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(8 * time.Second))
	br := bufio.NewReader(conn)
	hdr, err := br.Peek(5)
	if err != nil {
		return
	}
	hello, _ := br.Peek(5 + int(binary.BigEndian.Uint16(hdr[3:5])))
	if f.silent || (f.blockName != "" && bytes.Contains(hello, []byte(f.blockName))) {
		_, _ = io.Copy(io.Discard, br)
		return
	}
	out := &blackholeConn{Conn: conn, pause: f.pause}
	if f.cutAfter > 0 && (f.cutTimes == 0 || f.seen.Add(1) <= f.cutTimes) {
		out.limit = f.cutAfter
	}
	tc := tls.Server(joinedConn{Conn: out, r: br}, &tls.Config{Certificates: []tls.Certificate{cert}, DynamicRecordSizingDisabled: true})
	req := bufio.NewReader(tc)
	want := int64(0)
	for {
		line, err := req.ReadString('\n')
		if err != nil {
			return
		}
		if strings.HasPrefix(line, "Range: bytes=0-") {
			_, _ = fmt.Sscanf(line, "Range: bytes=0-%d", &want)
			want++
		}
		if line == "\r\n" {
			break
		}
	}
	_, _ = fmt.Fprintf(tc, "HTTP/1.1 206 Partial Content\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", want)
	chunk := make([]byte, 1024)
	for sent := int64(0); sent < want; sent += int64(len(chunk)) {
		if _, err := tc.Write(chunk); err != nil {
			return
		}
	}
	_, _ = io.Copy(io.Discard, br)
}

type joinedConn struct {
	net.Conn
	r io.Reader
}

func (j joinedConn) Read(p []byte) (int, error) { return j.r.Read(p) }

func startProviders(t *testing.T, fakes map[string]*fakeProvider) *ProbeNet {
	t.Helper()
	ts := httptest.NewTLSServer(nil)
	cert := ts.TLS.Certificates[0]
	ts.Close()
	addrs := map[string]string{}
	for ip, f := range fakes {
		if f.refuse {
			continue
		}
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ln.Close() })
		addrs[ip] = ln.Addr().String()
		go func(f *fakeProvider) {
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				go f.serve(c, cert)
			}
		}(f)
	}
	return &ProbeNet{CustomDialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, _ := net.SplitHostPort(addr)
		real, ok := addrs[host]
		if !ok {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		var d net.Dialer
		return d.DialContext(ctx, "tcp", real)
	}}
}

func TestProviderPathStatuses(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		fake *fakeProvider
		want string
	}{
		{"open", &fakeProvider{}, PathOpen},
		{"cut once", &fakeProvider{cutAfter: 22 * 1024, cutTimes: 1}, PathOpen},
		{"silent under any name", &fakeProvider{silent: true}, PathIPGreylisted},
		{"silent under its own name", &fakeProvider{blockName: "provider.example"}, PathNameFiltered},
		{"no TCP", &fakeProvider{refuse: true}, PathIPBlocked},
	}
	fakes := map[string]*fakeProvider{}
	for i, c := range cases {
		fakes[fmt.Sprintf("192.0.2.%d", i+10)] = c.fake
	}
	pn := startProviders(t, fakes)
	var wg sync.WaitGroup
	for i, c := range cases {
		wg.Add(1)
		go func(i int, name, want string) {
			defer wg.Done()
			got := probeProviderPath(context.Background(), pn, providerTarget{"P", ClassHosting, "provider.example", "", "/f", 443}, fmt.Sprintf("192.0.2.%d", i+10), 600*time.Millisecond)
			if got.Status != want {
				t.Errorf("%s: status %s, want %s (%+v)", name, got.Status, want, got)
			}
		}(i, c.name, c.want)
	}
	wg.Wait()
}

func TestFlowCutoffNeedsTwoCutsAndAWorkingSmallRequest(t *testing.T) {
	t.Parallel()
	pn := startProviders(t, map[string]*fakeProvider{
		"192.0.2.10": {cutAfter: 22 * 1024},
		"192.0.2.11": {cutAfter: 900},
	})
	target := providerTarget{"P", ClassHosting, "provider.example", "", "/f", 443}
	cut := probeProviderPath(context.Background(), pn, target, "192.0.2.10", 600*time.Millisecond)
	if cut.Status != PathFlowCutoff || !cut.Confirmed || cut.StoppedHow != "silent" || cut.StoppedPackets < 14 || cut.StoppedPackets > 20 {
		t.Errorf("a path that stops after 22 KB: %+v", cut)
	}
	dead := probeProviderPath(context.Background(), pn, target, "192.0.2.11", 600*time.Millisecond)
	if dead.Status == PathFlowCutoff || dead.Status == PathOpen {
		t.Errorf("a path that never delivers even a small answer was called %s", dead.Status)
	}
}

func TestSlowedProviderIsComparedWithTheOthers(t *testing.T) {
	t.Parallel()
	pn := startProviders(t, map[string]*fakeProvider{"192.0.2.10": {}, "192.0.2.11": {pause: 60 * time.Millisecond}})
	target := providerTarget{"P", ClassHosting, "provider.example", "", "/f", 443}
	got := runProviderPaths(context.Background(), pn, []providerTarget{target, target}, []string{"192.0.2.10", "192.0.2.11"}, 1500*time.Millisecond)
	if got[0].Status != PathOpen || got[1].Status != PathFlowSlowed {
		t.Errorf("fast provider %+v, slowed provider %+v", got[0], got[1])
	}
	alone := runProviderPaths(context.Background(), pn, []providerTarget{target}, []string{"192.0.2.11"}, 1500*time.Millisecond)
	if alone[0].Status != PathOpen {
		t.Errorf("a slow line with nothing to compare against was called %s", alone[0].Status)
	}
}

func TestProviderPathReportsAnExpiredDeadline(t *testing.T) {
	t.Parallel()
	pn := startProviders(t, map[string]*fakeProvider{"192.0.2.10": {cutAfter: 22 * 1024}})
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	got := probeProviderPath(ctx, pn, providerTarget{"P", ClassHosting, "provider.example", "", "/f", 443}, "192.0.2.10", 3*time.Second)
	if got.Status != PathNotFinished {
		t.Errorf("status %s after the scan ran out of time, want %s", got.Status, PathNotFinished)
	}
}

func TestMeasureUDPMatchesAnswersToPackets(t *testing.T) {
	t.Parallel()
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	go func() {
		buf := make([]byte, 2048)
		for n := 0; ; n++ {
			l, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			if n < 5 {
				_, _ = pc.WriteTo(buf[:l], from)
				_, _ = pc.WriteTo(buf[:l], from)
			}
		}
	}()
	port := pc.LocalAddr().(*net.UDPAddr).Port
	got := measureUDP(context.Background(), &ProbeNet{}, udpTarget{"local", UDPKindSmall, "127.0.0.1", port}, 12, 5*time.Millisecond, 200*time.Millisecond)
	if got.Pattern != "111110000000" || got.Received != 5 || got.LossPct != 58.33 || !patternStopsMidway(got.Pattern) {
		t.Errorf("answers to the first five packets only: %+v", got)
	}
}

func TestPatternStopsMidway(t *testing.T) {
	for pattern, want := range map[string]bool{
		"1111111111111111": false, "0000000000000000": false, "1111100000000000": true,
		"1011111000000000": true, "1111111111110000": false, "0100000000000000": false, "1010100000000000": false,
	} {
		if got := patternStopsMidway(pattern); got != want {
			t.Errorf("%s: got %v", pattern, got)
		}
	}
}

func pathSample() *PathReport {
	return &PathReport{
		Providers: []ProviderPath{
			{Provider: "Cloudflare", Class: ClassCDN, Status: PathOpen}, {Provider: "Google", Class: ClassCDN, Status: PathOpen},
			{Provider: "Akamai", Class: ClassCDN, Status: PathFlowCutoff, StoppedPackets: 36}, {Provider: "OVH", Class: ClassHosting, Status: PathFlowCutoff, StoppedPackets: 17},
			{Provider: "Linode", Class: ClassHosting, Status: PathIPBlocked}, {Provider: "Vultr", Class: ClassHosting, Status: PathIPGreylisted},
		},
		UDP: []UDPHealth{
			{Kind: UDPKindSmall, Sent: 16, LossPct: 93.75, Pattern: "0000000000100000"},
			{Kind: UDPKindSmall, Sent: 16, LossPct: 31.25, Pattern: "1110010111110110"},
			{Kind: UDPKindLarge, Sent: 16, LossPct: 12.5, Pattern: "1111111111100111"},
		},
	}
}

func TestSummaryNamesTheAffectedProviders(t *testing.T) {
	s := BuildDiagnosisSummary(&Report{Paths: pathSample()})
	if strings.Join(s.FlowCutoffProviders, ",") != "Akamai,OVH" || s.FlowCutoffMinPackets != 17 || s.FlowCutoffPackets != 36 {
		t.Errorf("cutoff providers %v, %d to %d packets", s.FlowCutoffProviders, s.FlowCutoffMinPackets, s.FlowCutoffPackets)
	}
	if strings.Join(s.GreylistedProviders, ",") != "Linode,Vultr" || !s.UDPSelectiveLoss || s.UDPFlowCutoff {
		t.Errorf("greylisted %v, udp loss %v, udp cutoff %v", s.GreylistedProviders, s.UDPSelectiveLoss, s.UDPFlowCutoff)
	}
	tags := strings.Join(s.DPIFingerprint, " ")
	for _, tag := range []string{"FLOW_CUTOFF_EARLY", "HOSTING_IP_GREYLIST", "UDP_SELECTIVE_LOSS"} {
		if !strings.Contains(tags, tag) {
			t.Errorf("sign %s is missing from %s", tag, tags)
		}
	}
	if s.RootCauseVerdict != "ISP_CORE_FILTERING_CONFIRMED" || len(s.FindingsEN) != len(s.FindingsFA) || !strings.Contains(strings.Join(s.FindingsEN, " "), "17 to 36 packets") {
		t.Errorf("verdict %s, findings %q", s.RootCauseVerdict, s.FindingsEN)
	}
}

func TestSummaryIsCautious(t *testing.T) {
	clean := BuildDiagnosisSummary(&Report{})
	tunnel := pathSample()
	tunnel.Tunnel = true
	s := BuildDiagnosisSummary(&Report{Paths: tunnel})
	if !s.TunnelInPath || len(s.FlowCutoffProviders)+len(s.GreylistedProviders) > 0 || s.UDPSelectiveLoss || s.HealthScore != clean.HealthScore {
		t.Errorf("results behind a VPN were blamed on the ISP: %+v", s)
	}
	lossyLine := pathSample()
	lossyLine.TCPControlLoss = 38
	if s := BuildDiagnosisSummary(&Report{Paths: lossyLine}); s.UDPSelectiveLoss {
		t.Error("UDP loss was called selective although TCP loses packets too")
	}
	noCDN := pathSample()
	noCDN.Providers[0].Status, noCDN.Providers[1].Status = PathIPBlocked, PathIPBlocked
	if s := BuildDiagnosisSummary(&Report{Paths: noCDN}); len(s.GreylistedProviders) > 0 {
		t.Error("hosting addresses were called restricted although nothing else works either")
	}
	oneHost := pathSample()
	oneHost.Providers[4].Status = PathOpen
	if s := BuildDiagnosisSummary(&Report{Paths: oneHost}); len(s.GreylistedProviders) > 0 {
		t.Error("one unreachable server is not enough to report restricted addresses")
	}
}

func TestDetectTunnel(t *testing.T) {
	t.Parallel()
	silent := &ProbeNet{CustomDialContext: func(ctx context.Context, _, _ string) (net.Conn, error) { <-ctx.Done(); return nil, ctx.Err() }}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if DetectTunnel(ctx, silent) {
		t.Error("a line where reserved addresses do not answer was called a tunnel")
	}
	answersAll := &ProbeNet{CustomDialContext: func(context.Context, string, string) (net.Conn, error) {
		a, b := net.Pipe()
		go func() { _, _ = io.Copy(io.Discard, b) }()
		return a, nil
	}}
	ctx2, cancel2 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel2()
	if !DetectTunnel(ctx2, answersAll) {
		t.Error("a path that accepts connections to reserved addresses was not recognised")
	}
}
