package paneltune

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

func startLinkMockTLS(t *testing.T, network string, addr string, freezeAbove int) int {
	t.Helper()
	ts := httptest.NewTLSServer(nil)
	cert := ts.TLS.Certificates[0]
	ts.Close()
	ln, err := net.Listen(network, addr)
	if err != nil {
		t.Skipf("skipping %s listener: %v", network, err)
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
			}(c)
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestProbeLinksQuotaFrozenAndIPv6(t *testing.T) {
	frozenPort := startLinkMockTLS(t, "tcp4", "127.0.0.1:0", 1400)
	v6Port := startLinkMockTLS(t, "tcp6", "[::1]:0", 0)
	pn, err := filternet.NewProbeNet("", "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	links := []string{
		"vless://11111111-1111-1111-1111-111111111111@127.0.0.1:" + strconv.Itoa(frozenPort) + "?security=tls&sni=example.com#frozen",
		"vless://11111111-1111-1111-1111-111111111111@[::1]:" + strconv.Itoa(v6Port) + "?security=tls&sni=example.com#v6ok",
	}
	res := ProbeLinks(context.Background(), pn, links, nil)
	if res[0].Status != LinkQuotaFrozen {
		t.Fatalf("expected frozen link status %q, got %+v", LinkQuotaFrozen, res[0])
	}
	if res[1].Status != LinkOK {
		t.Fatalf("expected IPv6 loopback link status %q, got %+v", LinkOK, res[1])
	}
}
