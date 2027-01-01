package filternet

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func extractClientHelloSNI(buf []byte) string {
	if len(buf) < 43 || buf[0] != 0x16 {
		return ""
	}
	pos := 43
	if pos >= len(buf) {
		return ""
	}
	sidLen := int(buf[pos])
	pos += 1 + sidLen
	if pos+2 > len(buf) {
		return ""
	}
	csLen := int(binary.BigEndian.Uint16(buf[pos : pos+2]))
	pos += 2 + csLen
	if pos >= len(buf) {
		return ""
	}
	compLen := int(buf[pos])
	pos += 1 + compLen
	if pos+2 > len(buf) {
		return ""
	}
	extEnd := pos + 2 + int(binary.BigEndian.Uint16(buf[pos:pos+2]))
	pos += 2
	if extEnd > len(buf) {
		extEnd = len(buf)
	}
	for pos+4 <= extEnd {
		et := binary.BigEndian.Uint16(buf[pos : pos+2])
		el := int(binary.BigEndian.Uint16(buf[pos+2 : pos+4]))
		pos += 4
		if et == 0 && pos+5 <= extEnd {
			nl := int(binary.BigEndian.Uint16(buf[pos+3 : pos+5]))
			if pos+5+nl <= extEnd {
				return string(buf[pos+5 : pos+5+nl])
			}
		}
		pos += el
	}
	return ""
}

func startQuotaMockServer(t *testing.T, handler func(conn net.Conn, sni string, cert tls.Certificate)) string {
	t.Helper()
	ts := httptest.NewTLSServer(nil)
	cert := ts.TLS.Certificates[0]
	ts.Close()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(4 * time.Second))
				br := bufio.NewReader(conn)
				hdr, err := br.Peek(5)
				if err != nil {
					return
				}
				recLen := 5 + int(binary.BigEndian.Uint16(hdr[3:5]))
				hello, _ := br.Peek(recLen)
				sni := extractClientHelloSNI(hello)
				handler(joinedConn{Conn: conn, r: br}, sni, cert)
			}(c)
		}
	}()
	return ln.Addr().String()
}

func serveHTTPOverTLS(conn net.Conn, cert tls.Certificate, freezeAbove int) {
	tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}})
	if err := tc.Handshake(); err != nil {
		return
	}
	defer tc.Close()
	var buf bytes.Buffer
	tmp := make([]byte, 2048)
	for {
		n, err := tc.Read(tmp)
		if n > 0 {
			buf.Write(tmp[:n])
			if freezeAbove > 0 && buf.Len() >= freezeAbove {
				time.Sleep(3 * time.Second)
				return
			}
			if bytes.Contains(buf.Bytes(), []byte("\r\n\r\n")) {
				_, _ = io.WriteString(tc, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func TestRunQuotaChecksAndDiagnosisSummary(t *testing.T) {
	cfAddr := startQuotaMockServer(t, func(conn net.Conn, sni string, cert tls.Certificate) {
		if sni == "cloudflare-ech.com" || sni == "workers.dev" {
			time.Sleep(3 * time.Second)
			return
		}
		if sni == "pages.dev" {
			return
		}
		serveHTTPOverTLS(conn, cert, 0)
	})
	hostAddr := startQuotaMockServer(t, func(conn net.Conn, sni string, cert tls.Certificate) {
		if sni == "www.google.com" {
			time.Sleep(3 * time.Second)
			return
		}
		serveHTTPOverTLS(conn, cert, 1400)
	})
	googleAddr := startQuotaMockServer(t, func(conn net.Conn, sni string, cert tls.Certificate) {
		serveHTTPOverTLS(conn, cert, 0)
	})

	pn := &ProbeNet{CustomDialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, _ := net.SplitHostPort(addr)
		var target string
		switch host {
		case "162.159.140.220":
			target = cfAddr
		case "78.46.170.2", "141.95.207.211":
			target = hostAddr
		case "142.251.147.7":
			target = googleAddr
		default:
			<-ctx.Done()
			return nil, ctx.Err()
		}
		var d net.Dialer
		return d.DialContext(ctx, "tcp", target)
	}}

	qr := runQuotaChecksWithTiming(context.Background(), pn, false, 8*time.Second, 450*time.Millisecond)
	if !qr.PostHandshakeQuota || qr.QuotaCliffBytes != 1400 {
		t.Fatalf("expected post-handshake quota detection, got %+v", qr)
	}
	if !qr.SameIPSNIWhitelist || !qr.ECHOuterSNIBlocked {
		t.Fatalf("expected same-IP whitelist and ECH block detection, got %+v", qr)
	}
	if !qr.ASNBoundWhitelist {
		t.Fatalf("expected ASN-bound spoof block detection, got %+v", qr)
	}

	rep := &Report{
		ReportID: "FN-QUOTA",
		Paths:    &PathReport{Quota: qr},
		Speedtest: SpeedtestReport{
			LocalGateway: LatencyTier{Sent: 5, OK: true, LossPct: 0, MedianMs: 1.5},
			DomesticTier: LatencyTier{Sent: 5, OK: true, LossPct: 20, MedianMs: 150},
			ForeignTier:  LatencyTier{Sent: 5, OK: true, LossPct: 25, MedianMs: 180},
		},
	}
	sum := BuildDiagnosisSummary(rep)
	if !sum.PostHandshakeQuotaDetected || !sum.ASNBoundSNIWhitelist || !sum.ECHOuterSNIBlocked {
		t.Fatalf("summary flags missing: %+v", sum)
	}
	if sum.DPIProfile != "POST_HANDSHAKE_QUOTA_WHITELIST" {
		t.Fatalf("unexpected DPIProfile: %s", sum.DPIProfile)
	}
	if sum.RootCauseVerdict != "ISP_CORE_FILTERING_CONFIRMED" {
		t.Fatalf("unexpected verdict: %s", sum.RootCauseVerdict)
	}
	fp := strings.Join(sum.DPIFingerprint, ",")
	for _, want := range []string{"POST_HANDSHAKE_TCP_QUOTA", "ASN_BOUND_SNI_WHITELIST", "CLOUDFLARE_ECH_BLOCKED"} {
		if !strings.Contains(fp, want) {
			t.Fatalf("missing fingerprint %s in %s", want, fp)
		}
	}
	hiddify := BuildHiddifySnippetJSON(sum)
	if strings.Contains(hiddify, `"mux"`) {
		t.Fatalf("Mux must remain disabled on post-handshake quota path:\n%s", hiddify)
	}
	xray := BuildXrayFragmentJSON(sum)
	if strings.Contains(xray, `"mux"`) {
		t.Fatalf("Xray mux must remain disabled on post-handshake quota path:\n%s", xray)
	}
	if !strings.Contains(xray, `"UseIP"`) {
		t.Fatalf("expected UseIP domainStrategy for IPv6 quota bypass:\n%s", xray)
	}
}
