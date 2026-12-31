package studio

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudioServerSecurityAndEndpoints(t *testing.T) {
	srv, err := NewServer(Options{
		Addr:         "127.0.0.1:18799",
		Lang:         "fa",
		NoLaunch:     true,
		BackupDir:    t.TempDir(),
		ReportsDir:   t.TempDir(),
		SettingsPath: filepath.Join(t.TempDir(), "studio.json"),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewUnstartedServer(nil)
	bound := ts.Listener.Addr().String()
	ts.Config.Handler = srv.Handler(bound)
	ts.Start()
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET / status = %d", resp.StatusCode)
	}
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	_ = resp.Body.Close()
	html := buf.String()
	for _, must := range []string{"FilterNet Studio", `<html lang="fa" dir="rtl"`, srv.Token()} {
		if !strings.Contains(html, must) {
			t.Fatalf("studio index missing %q", must)
		}
	}
	csp := resp.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self';") || !strings.Contains(csp, "connect-src 'self'") {
		t.Fatalf("index must allow only its own script file, got CSP %q", csp)
	}
	css, err := http.Get(ts.URL + "/app.css")
	if err != nil {
		t.Fatalf("GET /app.css: %v", err)
	}
	cssBody, _ := io.ReadAll(css.Body)
	_ = css.Body.Close()
	for _, must := range []string{"FNVazir", "FNMono", "data:font/woff2;base64,"} {
		if !strings.Contains(string(cssBody), must) {
			t.Fatalf("app.css missing %q", must)
		}
	}

	reqBadTok, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/state", nil)
	badTokResp, err := http.DefaultClient.Do(reqBadTok)
	if err != nil {
		t.Fatalf("bad token request: %v", err)
	}
	_ = badTokResp.Body.Close()
	if badTokResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on missing token, got %d", badTokResp.StatusCode)
	}

	reqBadHost, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/state", nil)
	reqBadHost.Host = "evil.example.com:80"
	reqBadHost.Header.Set("X-FilterNet-Token", srv.Token())
	badHostResp, err := http.DefaultClient.Do(reqBadHost)
	if err != nil {
		t.Fatalf("bad host request: %v", err)
	}
	_ = badHostResp.Body.Close()
	if badHostResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 on bad Host header, got %d", badHostResp.StatusCode)
	}

	postAPI := func(path string, payload any) (int, map[string]any) {
		b, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, ts.URL+path, bytes.NewReader(b))
		req.Header.Set("X-FilterNet-Token", srv.Token())
		req.Header.Set("Content-Type", "application/json")
		r, dErr := http.DefaultClient.Do(req)
		if dErr != nil {
			t.Fatalf("POST %s: %v", path, dErr)
		}
		defer r.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(r.Body).Decode(&out)
		return r.StatusCode, out
	}

	reqState, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/state", nil)
	reqState.Header.Set("X-FilterNet-Token", srv.Token())
	stResp, err := http.DefaultClient.Do(reqState)
	if err != nil || stResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/state failed: err=%v status=%v", err, stResp)
	}
	_ = stResp.Body.Close()

	code, prev := postAPI("/api/panel/preview", map[string]any{
		"panel_type": "xray",
		"raw_config": `{"inbounds":[{"protocol":"vless","port":443,"streamSettings":{"security":"reality","realitySettings":{"dest":"dns.google:443","serverNames":["dns.google"]}}}],"outbounds":[{"tag":"direct","protocol":"freedom"}]}`,
	})
	if code != http.StatusOK || prev["ok"] != true {
		t.Fatalf("raw xray preview failed: code=%d body=%+v", code, prev)
	}

	code, opt := postAPI("/api/sub/optimize", map[string]any{
		"input": "vless://11111111-1111-1111-1111-111111111111@example.com:443?security=reality&sni=dns.google&type=xhttp#demo",
	})
	if code != http.StatusOK || opt["ok"] != true {
		t.Fatalf("sub optimize failed: code=%d body=%+v", code, opt)
	}

	code, sc := postAPI("/api/vps/script", map[string]any{
		"options": map[string]any{"apply_sysctl": true, "apply_panels": true},
	})
	if code != http.StatusOK || sc["ok"] != true {
		t.Fatalf("vps script failed: code=%d body=%+v", code, sc)
	}

	oldRep := `{"report_id":"R1","summary":{"health_score":100,"root_cause_verdict":"CLEAN_UNFILTERED_CONNECTION"}}`
	newRep := `{"report_id":"R2","summary":{"health_score":40,"root_cause_verdict":"ISP_CORE_FILTERING_CONFIRMED","dpi_fingerprint":["SNI_RESET_INJECTION"]}}`
	code, df := postAPI("/api/diff", map[string]any{"old_text": oldRep, "new_text": newRep, "lang": "en"})
	if code != http.StatusOK || df["ok"] != true {
		t.Fatalf("diff endpoint failed: code=%d body=%+v", code, df)
	}
}
