package paneltune

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

func TestParseLinkEndpoint(t *testing.T) {
	b64 := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	good := []struct {
		link, protocol, transport, security, host, sni, name string
		port                                                 int
		udp                                                  bool
	}{
		{"vless://u@h.example:8443?type=xhttp&security=reality&sni=a.example#My%20node", "vless", "xhttp", "reality", "h.example", "a.example", "My node", 8443, false},
		{"vless://u@[2001:db8::1]:443?security=tls", "vless", "tcp", "tls", "2001:db8::1", "", "", 443, false},
		{"trojan://p@h.example:443#T", "trojan", "tcp", "tls", "h.example", "", "T", 443, false},
		{"hy2://p@h.example:443?sni=s.example", "hy2", "quic", "tls", "h.example", "s.example", "", 443, true},
		{"vmess://" + b64(`{"ps":"نود","add":"h.example","port":"2053","net":"ws","tls":"tls","host":"w.example"}`), "vmess", "ws", "tls", "h.example", "w.example", "نود", 2053, false},
		{"vmess://" + b64(`{"add":"h.example","port":80,"net":"kcp"}`), "vmess", "kcp", "", "h.example", "", "", 80, true},
		{"ss://" + b64("aes-256-gcm:pw@h.example:8388") + "#Old", "ss", "tcp", "", "h.example", "", "Old", 8388, false},
		{"ss://" + b64("aes-256-gcm:pw") + "@h.example:8388#New", "ss", "tcp", "", "h.example", "", "New", 8388, false},
	}
	for _, c := range good {
		ep, err := ParseLinkEndpoint(c.link)
		want := LinkEndpoint{Name: c.name, Protocol: c.protocol, Transport: c.transport, Security: c.security, Host: c.host, Port: c.port, SNI: c.sni, UDP: c.udp}
		if err != nil || ep != want {
			t.Errorf("%s\n got %+v, %v\nwant %+v", c.link, ep, err, want)
		}
	}
	for _, link := range []string{"", "vmess://%%%", "vmess://" + b64("[]"), "vless://nohost", "http://h.example:80", "ss://", "vless://u@h.example:99999"} {
		if ep, err := ParseLinkEndpoint(link); err == nil {
			t.Errorf("ParseLinkEndpoint(%q) = %+v, want an error", link, ep)
		}
	}
}

func TestProbeLinksAgainstLocalServers(t *testing.T) {
	srv := httptest.NewTLSServer(nil)
	defer srv.Close()
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedAddr := closed.Addr().String()
	_ = closed.Close()
	pn, err := filternet.NewProbeNet("", "", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	links := []string{
		"trojan://p@" + srv.Listener.Addr().String() + "?sni=example.com#tls",
		"ss://YWVzOnB3@" + closedAddr + "#closed",
		"wireguard://k@127.0.0.1:51820#wg",
		"vless://broken",
	}
	want := []string{LinkOK, LinkRefused, LinkUntestable, LinkInvalid}
	calls := 0
	got := ProbeLinks(context.Background(), pn, links, func(r LinkProbeResult) { calls++ })
	for i, r := range got {
		if r.Index != i || r.Status != want[i] {
			t.Errorf("link %d: index %d, status %q; want %q", i, r.Index, r.Status, want[i])
		}
	}
	if calls != len(links) {
		t.Errorf("onResult ran %d times, want %d", calls, len(links))
	}
}

func TestExtractLinksReadsBase64Subscriptions(t *testing.T) {
	plain := "vless://u@a.example:443\r\n# comment\n\ntrojan://p@b.example:443"
	for _, in := range []string{plain, base64.StdEncoding.EncodeToString([]byte(plain))} {
		if got := ExtractLinks(in); len(got) != 2 {
			t.Errorf("got %d links from %.30q, want 2", len(got), in)
		}
	}
	many := make([]string, MaxProbeLinks+5)
	for i := range many {
		many[i] = fmt.Sprintf("vless://broken%d", i)
	}
	if got := ProbeLinks(context.Background(), nil, ExtractLinks(strings.Join(many, "\n")), nil); len(got) != MaxProbeLinks {
		t.Errorf("probed %d links, want the cap of %d", len(got), MaxProbeLinks)
	}
}
