package studio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/history"
)

type testStudio struct {
	t    *testing.T
	srv  *Server
	url  string
	opts Options
}

func newTestStudio(t *testing.T) *testStudio {
	t.Helper()
	root := t.TempDir()
	opts := Options{NoLaunch: true, BackupDir: filepath.Join(root, "backups"), ReportsDir: filepath.Join(root, "reports"), SettingsPath: filepath.Join(root, "studio.json")}
	srv, err := NewServer(opts)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewUnstartedServer(nil)
	ts.Config.Handler = srv.Handler(ts.Listener.Addr().String())
	ts.Start()
	t.Cleanup(ts.Close)
	return &testStudio{t: t, srv: srv, url: ts.URL, opts: opts}
}

func (s *testStudio) raw(path string, body any) (int, []byte) {
	s.t.Helper()
	method, rd := http.MethodGet, io.Reader(nil)
	if body != nil {
		b, _ := json.Marshal(body)
		method, rd = http.MethodPost, bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, s.url+path, rd)
	req.Header.Set("X-FilterNet-Token", s.srv.Token())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, out
}

func (s *testStudio) call(path string, body any, into any) int {
	s.t.Helper()
	code, out := s.raw(path, body)
	if into != nil {
		if err := json.Unmarshal(out, into); err != nil {
			s.t.Fatalf("%s: %v in %.200s", path, err, out)
		}
	}
	return code
}

func sampleReport(id, at string, passed bool) string {
	outcome := "TCP_RST_INJECTED"
	if passed {
		outcome = "TLS_SERVER_HELLO"
	}
	return fmt.Sprintf(`{"report_id":%q,"generated_at_utc":%q,"operator_label":"Test ISP","dpi":{"x_normal":{"ok":%v,"outcome":%q,"tcp_ms":10},"x_rec_split_5":{"ok":true,"outcome":"TLS_SERVER_HELLO","tcp_ms":10}}}`, id, at, passed, outcome)
}

func TestSettingsSurviveARestart(t *testing.T) {
	s := newTestStudio(t)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		for _, body := range []map[string]any{{"theme": "light"}, {"lang": "en"}, {"monitor_interval_min": 60}} {
			wg.Add(1)
			go func(body map[string]any) {
				defer wg.Done()
				if code := s.call("/api/settings", body, nil); code != http.StatusOK {
					t.Errorf("save %v: status %d", body, code)
				}
			}(body)
		}
	}
	wg.Wait()
	again, err := NewServer(s.opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := again.currentSettings(); got.Theme != "light" || got.Lang != "en" || got.Interval != 60 {
		t.Fatalf("settings after restart: %+v", got)
	}
	s.call("/api/settings", map[string]any{"lang": "xx", "theme": "<b>", "monitor_interval_min": 1}, nil)
	if got := s.srv.currentSettings(); got.Theme != "dark" || got.Lang != "fa" || got.Interval != 30 {
		t.Fatalf("bad values were kept: %+v", got)
	}
}

func TestPathInside(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "reports")
	if _, err := history.PathInside(dir, filepath.Join(dir, "a.json")); err != nil {
		t.Errorf("own file refused: %v", err)
	}
	for _, p := range []string{"", dir, filepath.Join(root, "reports-old", "a.json"), dir + "/../a.json", "/etc/passwd"} {
		if got, err := history.PathInside(dir, p); err == nil {
			t.Errorf("pathInside accepted %q as %q", p, got)
		}
	}
}

func TestHistoryImportCompareDelete(t *testing.T) {
	s := newTestStudio(t)
	var res struct {
		OK      bool
		Error   string
		History []history.Item
	}
	s.call("/api/report/import", map[string]any{"report_text": sampleReport("FN-1", "2026-12-01T10:00:00Z", true)}, &res)
	s.call("/api/report/import", map[string]any{"report_text": sampleReport("FN-2", "2026-12-02T10:00:00Z", false)}, &res)
	s.call("/api/report/import", map[string]any{"report_text": sampleReport("FN-2", "2026-12-02T10:00:00Z", false)}, &res)
	if len(res.History) != 2 || res.History[0].ID != "FN-2" || res.History[1].Passed != 2 || res.History[0].Passed != 1 {
		t.Fatalf("history after importing two reports, one of them twice: %+v", res.History)
	}
	if code := s.call("/api/report/import", map[string]any{"report_text": `{"name":"package.json"}`}, &res); code != http.StatusBadRequest {
		t.Errorf("an unrelated JSON file was imported with status %d", code)
	}

	var df struct {
		Diff filternet.ReportDiff
		Old  history.Item
		New  history.Item
	}
	if code := s.call("/api/diff", map[string]any{"old_path": res.History[1].Path, "new_path": res.History[0].Path}, &df); code != http.StatusOK || df.Old.ID != "FN-1" || df.New.ID != "FN-2" {
		t.Fatalf("diff by path: status %d, %+v", code, df)
	}

	outside := filepath.Join(t.TempDir(), "keep.json")
	if err := os.WriteFile(outside, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := s.call("/api/report/delete", map[string]any{"path": outside}, nil); code != http.StatusBadRequest {
		t.Errorf("deleting outside the reports folder: status %d", code)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Errorf("file outside the reports folder is gone: %v", err)
	}
	s.call("/api/report/delete", map[string]any{"path": res.History[0].Path}, &res)
	if len(res.History) != 1 || res.History[0].ID != "FN-1" {
		t.Fatalf("history after delete: %+v", res.History)
	}
}

func TestNotableChange(t *testing.T) {
	same := filternet.ReportDiff{OldVerdict: "A", NewVerdict: "A"}
	with := func(f func(*filternet.ReportDiff)) filternet.ReportDiff { d := same; f(&d); return d }
	cases := []struct {
		name string
		diff filternet.ReportDiff
		want bool
	}{
		{"nothing", same, false},
		{"small score move", with(func(d *filternet.ReportDiff) { d.ScoreDelta = -10 }), false},
		{"one method flips", with(func(d *filternet.ReportDiff) { d.LostEvasions = []string{"split_2b"} }), false},
		{"large drop", with(func(d *filternet.ReportDiff) { d.ScoreDelta = -15 }), true},
		{"new verdict", with(func(d *filternet.ReportDiff) { d.NewVerdict = "B" }), true},
		{"new fingerprint", with(func(d *filternet.ReportDiff) { d.AddedFingerprints = []string{"X"} }), true},
	}
	for _, c := range cases {
		if got := history.Notable(c.diff); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestToolRequestsAreValidated(t *testing.T) {
	s := newTestStudio(t)
	many := make([]string, maxSitesPerCheck+1)
	for i := range many {
		many[i] = fmt.Sprintf("site%d.example", i)
	}
	for _, c := range []struct {
		path string
		body map[string]any
	}{
		{"/api/site/check", map[string]any{"domains": []string{" "}}},
		{"/api/site/check", map[string]any{"domains": many}},
		{"/api/links/test", map[string]any{"input": "hello"}},
		{"/api/qr", map[string]any{"text": ""}},
		{"/api/qr", map[string]any{"text": strings.Repeat("x", 5000)}},
	} {
		if code := s.call(c.path, c.body, nil); code != http.StatusBadRequest {
			t.Errorf("%s with %.40v: status %d, want 400", c.path, c.body, code)
		}
	}

	code, out := s.raw("/api/links/test", map[string]any{"links": []string{"vless://broken", "wireguard://k@127.0.0.1:1"}})
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if code != http.StatusOK || len(lines) != 3 {
		t.Fatalf("link test: status %d, %d lines, want a header and one line per link:\n%s", code, len(lines), out)
	}
}

func TestQRStructure(t *testing.T) {
	m, err := EncodeQR("vless://u@example.com:443#نود")
	if err != nil {
		t.Fatal(err)
	}
	n := len(m)
	if (n-17)%4 != 0 {
		t.Fatalf("size %d is not a QR size", n)
	}
	for _, corner := range [][2]int{{0, 0}, {0, n - 7}, {n - 7, 0}} {
		for r := 0; r < 7; r++ {
			for c := 0; c < 7; c++ {
				edge := r == 0 || r == 6 || c == 0 || c == 6
				core := r >= 2 && r <= 4 && c >= 2 && c <= 4
				if m[corner[0]+r][corner[1]+c] != (edge || core) {
					t.Fatalf("finder pattern at %v is broken at %d,%d", corner, r, c)
				}
			}
		}
	}
	for i := 8; i < n-8; i++ {
		if m[6][i] != (i%2 == 0) || m[i][6] != (i%2 == 0) {
			t.Fatalf("timing pattern is broken at %d", i)
		}
	}
}

func TestPageTextsAreComplete(t *testing.T) {
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?:^|[\s{])(\w+): \["(?:[^"\\]|\\.)*", ?"(?:[^"\\]|\\.)*"\]`).FindAllStringSubmatch(studioAppJS, -1) {
		keys[m[1]] = true
	}
	used := regexp.MustCompile(`data-i18n(?:-label)?="(\w+)"`).FindAllStringSubmatch(studioIndexHTML, -1)
	used = append(used, regexp.MustCompile(`\bt\("(\w+)"[,)]`).FindAllStringSubmatch(studioAppJS, -1)...)
	if len(keys) < 200 || len(used) < 200 {
		t.Fatalf("found %d texts and %d uses; the patterns no longer match the page", len(keys), len(used))
	}
	for _, m := range used {
		if !keys[m[1]] {
			t.Errorf("text %q is used but not defined in both languages", m[1])
		}
	}
	ids := regexp.MustCompile(`\$\("([\w-]+)"\)|\bon\("([\w-]+)",`).FindAllStringSubmatch(studioAppJS, -1)
	for _, m := range ids {
		if id := m[1] + m[2]; !strings.Contains(studioIndexHTML, `id="`+id+`"`) {
			t.Errorf("script uses #%s, which is not in the page", id)
		}
	}
	if strings.Contains(studioAppJS, "innerHTML") || regexp.MustCompile(`\son\w+="`).MatchString(studioIndexHTML) {
		t.Error("the page must build its DOM without innerHTML or inline handlers")
	}
}
