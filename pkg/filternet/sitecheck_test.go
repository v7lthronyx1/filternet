package filternet

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNormalizeSiteHost(t *testing.T) {
	good := map[string]string{
		"Example.com":                      "example.com",
		" https://www.example.com/a?b=c ":  "www.example.com",
		"example.com:8443/path":            "example.com",
		"example.com.":                     "example.com",
		"http://user:pw@sub.example.co.uk": "sub.example.co.uk",
	}
	for in, want := range good {
		if got, err := NormalizeSiteHost(in); err != nil || got != want {
			t.Errorf("NormalizeSiteHost(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "localhost", "127.0.0.1", "https://192.168.1.1/", "a..b", "-a.com", "سایت.com", "exa mple.com"} {
		if got, err := NormalizeSiteHost(in); err == nil {
			t.Errorf("NormalizeSiteHost(%q) = %q, want an error", in, got)
		}
	}
}

func TestClassifySite(t *testing.T) {
	hello := TLSResult{TCPMs: 20, Outcome: "TLS_SERVER_HELLO"}
	reset := TLSResult{TCPMs: 20, Outcome: "TCP_RST_INJECTED"}
	page := HTTPFetchResult{HTTPCode: 200}
	cases := []struct {
		name     string
		poisoned bool
		tls      TLSResult
		control  bool
		http     HTTPFetchResult
		want     string
	}{
		{"open", false, hello, false, page, SiteOpen},
		{"only DNS forged", true, hello, false, page, SiteDNSPoisoned},
		{"reset on the name", false, reset, true, HTTPFetchResult{}, SiteSNIFiltered},
		{"reset whatever the name", false, reset, false, HTTPFetchResult{}, SiteTLSBlocked},
		{"no TCP", false, TLSResult{Outcome: "TCP_TIMEOUT"}, false, HTTPFetchResult{}, SiteUnreachable},
		{"forged redirect", false, TLSResult{TCPMs: 20, Outcome: "RAW_HTTP_302"}, false, HTTPFetchResult{}, SiteInjectedPage},
		{"stall after the handshake", false, hello, false, HTTPFetchResult{Err: "timeout"}, SiteNoResponse},
		{"stall with forged DNS", true, hello, false, HTTPFetchResult{Err: "timeout"}, SiteNoResponse},
		{"bad certificate", false, hello, false, HTTPFetchResult{Err: "x509: certificate signed by unknown authority"}, SiteCertInvalid},
		{"geo block", false, hello, false, HTTPFetchResult{HTTPCode: 403, BodyPreview: []byte("Forbidden")}, SiteRefuses},
		{"geo block with forged DNS", true, hello, false, HTTPFetchResult{HTTPCode: 403}, SiteRefuses},
		{"legal block", false, hello, false, HTTPFetchResult{HTTPCode: 451}, SiteRefuses},
		{"browser challenge", false, hello, false, HTTPFetchResult{HTTPCode: 403, BodyPreview: []byte("<title>Just a moment...</title>")}, SiteOpen},
	}
	for _, c := range cases {
		if got := classifySite(&SiteCheckResult{DNSPoisoned: c.poisoned}, c.tls, c.control, c.http); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}

func TestCanceledRunLeavesNoReport(t *testing.T) {
	out := filepath.Join(t.TempDir(), "r.json")
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	rep, err := Run(ctx, Options{OutputJSONPath: out, Quick: true, SkipSpeedtest: true, Region: "ir", OnPartial: func(string, *Report) {
		t.Error("partial result sent after cancel")
	}})
	if !errors.Is(err, ErrCanceled) || rep != nil {
		t.Fatalf("Run = %v, %v; want ErrCanceled", rep, err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("a canceled scan wrote %s", out)
	}
}
