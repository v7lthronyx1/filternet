package studio

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/paneltune"
)

type Options struct {
	Addr           string
	Lang           string
	NoLaunch       bool
	LoadReportPath string
	BackupDir      string
	ReportsDir     string
}

type IfaceInfo struct {
	Name string `json:"name"`
	IPv4 string `json:"ipv4"`
}

type ReportHistoryItem struct {
	ID         string `json:"id"`
	Path       string `json:"path"`
	CreatedUTC string `json:"created_utc"`
	Region     string `json:"region"`
	Verdict    string `json:"verdict"`
	Score      int    `json:"score"`
}

type Server struct {
	opts       Options
	token      string
	hostAddr   string
	reportsDir string
	backupDir  string
	mu         sync.Mutex
	activeRep  *filternet.Report
	activePlan paneltune.TunePlan
	scanCancel context.CancelFunc
	scanBusy   bool
}

func defaultReportsDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(os.TempDir(), "filternet-reports")
	}
	return filepath.Join(home, ".config", "filternet", "reports")
}

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func NewServer(opts Options) (*Server, error) {
	if opts.Lang != "en" && opts.Lang != "fa" {
		opts.Lang = "fa"
	}
	if strings.TrimSpace(opts.Addr) == "" {
		opts.Addr = "127.0.0.1:0"
	}
	repDir := strings.TrimSpace(opts.ReportsDir)
	if repDir == "" {
		repDir = defaultReportsDir()
	}
	bakDir := strings.TrimSpace(opts.BackupDir)
	if bakDir == "" {
		bakDir = paneltune.DefaultBackupDir()
	}
	s := &Server{
		opts:       opts,
		token:      newToken(),
		reportsDir: repDir,
		backupDir:  bakDir,
		activePlan: paneltune.PresetTunePlan("mci-loss-2026"),
	}
	if strings.TrimSpace(opts.LoadReportPath) != "" {
		rep, err := filternet.LoadReportJSON(opts.LoadReportPath)
		if err != nil {
			return nil, fmt.Errorf("load report %s: %w", opts.LoadReportPath, err)
		}
		s.activeRep = rep
		s.activePlan = paneltune.DeriveTunePlan(rep)
	}
	return s, nil
}

func (s *Server) Token() string {
	return s.token
}

func (s *Server) Handler(boundAddr string) http.Handler {
	s.hostAddr = boundAddr
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/state", s.guardAPI(s.handleState))
	mux.HandleFunc("/api/scan/stream", s.guardStream(s.handleScanStream))
	mux.HandleFunc("/api/scan/cancel", s.guardAPI(s.handleScanCancel))
	mux.HandleFunc("/api/report/import", s.guardAPI(s.handleReportImport))
	mux.HandleFunc("/api/report/load", s.guardAPI(s.handleReportLoad))
	mux.HandleFunc("/api/report/html", s.guardStream(s.handleReportHTML))
	mux.HandleFunc("/api/diff", s.guardAPI(s.handleDiff))
	mux.HandleFunc("/api/panel/preview", s.guardAPI(s.handlePanelPreview))
	mux.HandleFunc("/api/panel/apply", s.guardAPI(s.handlePanelApply))
	mux.HandleFunc("/api/panel/rollback", s.guardAPI(s.handlePanelRollback))
	mux.HandleFunc("/api/sub/optimize", s.guardAPI(s.handleSubOptimize))
	mux.HandleFunc("/api/vps/script", s.guardAPI(s.handleVPSScript))
	mux.HandleFunc("/api/vps/ssh-run", s.guardAPI(s.handleVPSSSHRun))
	mux.HandleFunc("/api/desktop/shortcut", s.guardAPI(s.handleDesktopShortcut))
	return mux
}

func (s *Server) allowedHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" {
		return false
	}
	if strings.EqualFold(h, s.hostAddr) {
		return true
	}
	_, port, err := net.SplitHostPort(s.hostAddr)
	if err == nil && port != "" {
		if h == "127.0.0.1:"+port || h == "localhost:"+port {
			return true
		}
	}
	return false
}

func (s *Server) guardAPI(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.allowedHost(r.Host) {
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "forbidden host header"})
			return
		}
		tok := strings.TrimSpace(r.Header.Get("X-FilterNet-Token"))
		if tok == "" || tok != s.token {
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "invalid session token"})
			return
		}
		next(w, r)
	}
}

func (s *Server) guardStream(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.allowedHost(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		tok := strings.TrimSpace(r.Header.Get("X-FilterNet-Token"))
		if tok == "" {
			tok = strings.TrimSpace(r.URL.Query().Get("token"))
		}
		if tok == "" || tok != s.token {
			http.Error(w, "invalid session token", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func detectIfaces() []IfaceInfo {
	var out []IfaceInfo
	ifaces, err := net.Interfaces()
	if err != nil {
		return out
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip4 := ip.To4(); ip4 != nil {
				out = append(out, IfaceInfo{Name: iface.Name, IPv4: ip4.String()})
				break
			}
		}
	}
	return out
}

func (s *Server) listHistory() []ReportHistoryItem {
	entries, err := os.ReadDir(s.reportsDir)
	if err != nil {
		return nil
	}
	var out []ReportHistoryItem
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		p := filepath.Join(s.reportsDir, e.Name())
		rep, err := filternet.LoadReportJSON(p)
		if err != nil {
			continue
		}
		out = append(out, ReportHistoryItem{
			ID:         rep.ReportID,
			Path:       p,
			CreatedUTC: rep.GeneratedAtUTC,
			Region:     rep.Region,
			Verdict:    rep.Summary.RootCauseVerdict,
			Score:      rep.Summary.HealthScore,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedUTC > out[j].CreatedUTC
	})
	if len(out) > 20 {
		out = out[:20]
	}
	return out
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if !s.allowedHost(r.Host) {
		http.Error(w, "forbidden host", http.StatusForbidden)
		return
	}
	htmlBytes, err := renderStudioHTML(s.token, s.opts.Lang)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	_, _ = w.Write(htmlBytes)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	rep := s.activeRep
	plan := s.activePlan
	busy := s.scanBusy
	s.mu.Unlock()
	backups, _ := paneltune.ListBackups(s.backupDir)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"app":        filternet.AppName,
		"version":    filternet.Version,
		"brand":      filternet.Brand,
		"author":     filternet.Author,
		"repo_url":   filternet.RepoURL,
		"os":         runtime.GOOS,
		"arch":       runtime.GOARCH,
		"lang":       s.opts.Lang,
		"interfaces": detectIfaces(),
		"presets":    paneltune.AvailablePresets(),
		"history":    s.listHistory(),
		"backups":    backups,
		"scan_busy":  busy,
		"report":     rep,
		"plan":       plan,
	})
}

func writeSSE(w http.ResponseWriter, flusher http.Flusher, event string, payload any) {
	raw, _ := json.Marshal(payload)
	_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(raw))
	flusher.Flush()
}

func (s *Server) handleScanStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")

	s.mu.Lock()
	if s.scanBusy {
		s.mu.Unlock()
		writeSSE(w, flusher, "error", map[string]any{"error": "a scan is already running"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	s.scanCancel = cancel
	s.scanBusy = true
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		s.scanCancel = nil
		s.scanBusy = false
		s.mu.Unlock()
	}()

	q := r.URL.Query()
	lang := q.Get("lang")
	if lang != "en" && lang != "fa" {
		lang = s.opts.Lang
	}
	region := filternet.NormalizeRegion(q.Get("region"))
	iface := strings.TrimSpace(q.Get("iface"))
	quick := q.Get("quick") == "1" || q.Get("quick") == "true"
	noSpeed := q.Get("nospeed") == "1" || q.Get("nospeed") == "true"
	redact := q.Get("redact") != "0" && q.Get("redact") != "false"
	operator := strings.TrimSpace(q.Get("operator"))

	_ = os.MkdirAll(s.reportsDir, 0o700)
	ts := time.Now().UTC().Format("20060102-150405")
	outHTML := filepath.Join(s.reportsDir, fmt.Sprintf("filternet-%s-%s.html", region, ts))
	outJSON := filepath.Join(s.reportsDir, fmt.Sprintf("filternet-%s-%s.json", region, ts))

	rep, err := filternet.Run(ctx, filternet.Options{
		OutputHTMLPath: outHTML,
		OutputJSONPath: outJSON,
		WriteHTML:      true,
		Lang:           lang,
		Region:         region,
		InterfaceName:  iface,
		RedactIP:       redact,
		Quick:          quick,
		SkipSpeedtest:  noSpeed,
		OperatorLabel:  operator,
		OnProgress: func(p filternet.Progress) {
			writeSSE(w, flusher, "progress", p)
		},
	})
	if err != nil {
		writeSSE(w, flusher, "error", map[string]any{"error": err.Error()})
		return
	}
	plan := paneltune.DeriveTunePlan(rep)
	s.mu.Lock()
	s.activeRep = rep
	s.activePlan = plan
	s.mu.Unlock()

	writeSSE(w, flusher, "done", map[string]any{
		"report":    rep,
		"plan":      plan,
		"json_path": outJSON,
		"html_path": outHTML,
		"history":   s.listHistory(),
	})
}

func (s *Server) handleScanCancel(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	cancel := s.scanCancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleReportImport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Preset     string          `json:"preset"`
		ReportJSON json.RawMessage `json:"report_json"`
		ReportText string          `json:"report_text"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 12<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if strings.TrimSpace(req.Preset) != "" {
		plan := paneltune.PresetTunePlan(req.Preset)
		s.mu.Lock()
		s.activePlan = plan
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "plan": plan, "preset": req.Preset})
		return
	}
	raw := req.ReportJSON
	if len(raw) == 0 && strings.TrimSpace(req.ReportText) != "" {
		raw = []byte(req.ReportText)
	}
	var rep filternet.Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid report JSON: " + err.Error()})
		return
	}
	rep.Summary = filternet.BuildDiagnosisSummary(&rep)
	plan := paneltune.DeriveTunePlan(&rep)
	s.mu.Lock()
	s.activeRep = &rep
	s.activePlan = plan
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "report": rep, "plan": plan})
}

func (s *Server) handleReportLoad(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	cleanPath := filepath.Clean(strings.TrimSpace(req.Path))
	if !strings.HasPrefix(cleanPath, filepath.Clean(s.reportsDir)) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "path outside reports directory"})
		return
	}
	rep, err := filternet.LoadReportJSON(cleanPath)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	plan := paneltune.DeriveTunePlan(rep)
	s.mu.Lock()
	s.activeRep = rep
	s.activePlan = plan
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "report": rep, "plan": plan})
}

func (s *Server) handleReportHTML(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	rep := s.activeRep
	s.mu.Unlock()
	if rep == nil {
		http.Error(w, "no active report", http.StatusNotFound)
		return
	}
	data, err := filternet.RenderHTMLBytes(rep)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", `attachment; filename="filternet-report.html"`)
	}
	_, _ = w.Write(data)
}

func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OldText string `json:"old_text"`
		NewText string `json:"new_text"`
		Lang    string `json:"lang"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 24<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	var oldRep, newRep filternet.Report
	if err := json.Unmarshal([]byte(req.OldText), &oldRep); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid old report JSON: " + err.Error()})
		return
	}
	if err := json.Unmarshal([]byte(req.NewText), &newRep); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid new report JSON: " + err.Error()})
		return
	}
	if (len(oldRep.DNS) > 0 || len(oldRep.DPI) > 0 || len(oldRep.Fastly) > 0) &&
		(oldRep.Version != filternet.Version || oldRep.Summary.LayerScores == (filternet.LayerScoreBreakdown{})) {
		oldRep.Summary = filternet.BuildDiagnosisSummary(&oldRep)
	}
	if (len(newRep.DNS) > 0 || len(newRep.DPI) > 0 || len(newRep.Fastly) > 0) &&
		(newRep.Version != filternet.Version || newRep.Summary.LayerScores == (filternet.LayerScoreBreakdown{})) {
		newRep.Summary = filternet.BuildDiagnosisSummary(&newRep)
	}
	diff := filternet.CompareReports(&oldRep, &newRep)
	lang := req.Lang
	if lang != "fa" && lang != "en" {
		lang = s.opts.Lang
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"diff": diff,
		"text": filternet.FormatReportDiff(diff, lang),
	})
}

type panelActionReq struct {
	PanelType     string              `json:"panel_type"`
	BaseURL       string              `json:"base_url"`
	Username      string              `json:"username"`
	Password      string              `json:"password"`
	TwoFactorCode string              `json:"two_factor_code"`
	Token         string              `json:"token"`
	BackendName   string              `json:"backend_name"`
	SessionCookie string              `json:"session_cookie"`
	InsecureTLS   bool                `json:"insecure_tls"`
	RebindPort443 bool                `json:"rebind_port_443"`
	RawConfig     string              `json:"raw_config"`
	BackupPath    string              `json:"backup_path"`
	Plan          *paneltune.TunePlan `json:"plan"`
}

func (s *Server) resolvePlan(override *paneltune.TunePlan) paneltune.TunePlan {
	if override != nil {
		return *override
	}
	s.mu.Lock()
	p := s.activePlan
	s.mu.Unlock()
	return p
}

func (s *Server) handlePanelPreview(w http.ResponseWriter, r *http.Request) {
	var req panelActionReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	plan := s.resolvePlan(req.Plan)
	kind := strings.ToLower(strings.TrimSpace(req.PanelType))
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	var (
		prev *paneltune.PanelPreview
		err  error
	)
	switch kind {
	case "3x-ui", "x-ui", "sanaei":
		ad := &paneltune.ThreeXUIAdapter{
			BaseURL:       req.BaseURL,
			Username:      req.Username,
			Password:      req.Password,
			TwoFactorCode: req.TwoFactorCode,
			SessionCookie: req.SessionCookie,
			InsecureTLS:   req.InsecureTLS,
			RebindPort443: req.RebindPort443,
		}
		prev, err = ad.Preview(ctx, plan)
	case "marzban", "marzneshin", "pasarguard":
		ad := &paneltune.MarzbanAdapter{
			PanelKind:     kind,
			BaseURL:       req.BaseURL,
			Username:      req.Username,
			Password:      req.Password,
			BearerToken:   req.Token,
			BackendName:   req.BackendName,
			InsecureTLS:   req.InsecureTLS,
			RebindPort443: req.RebindPort443,
		}
		prev, err = ad.Preview(ctx, plan)
	case "hiddify":
		ad := &paneltune.HiddifyAdapter{
			BaseURL:     req.BaseURL,
			APIKey:      req.Token,
			InsecureTLS: req.InsecureTLS,
		}
		prev, err = ad.Preview(ctx, plan)
	case "xray", "singbox":
		var cfg map[string]any
		if uErr := json.Unmarshal([]byte(req.RawConfig), &cfg); uErr != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid raw JSON: " + uErr.Error()})
			return
		}
		origBytes, _ := json.MarshalIndent(cfg, "", "  ")
		var ch []string
		if kind == "singbox" {
			ch = paneltune.PatchSingBoxConfigMap(cfg, plan)
		} else {
			ch = paneltune.PatchXrayConfigMap(cfg, plan, req.RebindPort443)
		}
		afterBytes, _ := json.MarshalIndent(cfg, "", "  ")
		prev = &paneltune.PanelPreview{
			PanelType:      kind,
			TargetURL:      "local-raw-json",
			Connected:      true,
			BeforeJSON:     string(origBytes),
			AfterJSON:      string(afterBytes),
			DiffText:       paneltune.UnifiedTextDiff(kind+".json", string(origBytes), string(afterBytes)),
			SummaryChanges: ch,
		}
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported panel_type: " + kind})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "preview": prev})
}

func (s *Server) handlePanelApply(w http.ResponseWriter, r *http.Request) {
	var req panelActionReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	plan := s.resolvePlan(req.Plan)
	kind := strings.ToLower(strings.TrimSpace(req.PanelType))
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()

	var (
		res *paneltune.PanelApplyResult
		err error
	)
	switch kind {
	case "3x-ui", "x-ui", "sanaei":
		ad := &paneltune.ThreeXUIAdapter{
			BaseURL:       req.BaseURL,
			Username:      req.Username,
			Password:      req.Password,
			TwoFactorCode: req.TwoFactorCode,
			SessionCookie: req.SessionCookie,
			InsecureTLS:   req.InsecureTLS,
			RebindPort443: req.RebindPort443,
		}
		res, err = ad.Apply(ctx, plan, s.backupDir)
	case "marzban", "marzneshin", "pasarguard":
		ad := &paneltune.MarzbanAdapter{
			PanelKind:     kind,
			BaseURL:       req.BaseURL,
			Username:      req.Username,
			Password:      req.Password,
			BearerToken:   req.Token,
			BackendName:   req.BackendName,
			InsecureTLS:   req.InsecureTLS,
			RebindPort443: req.RebindPort443,
		}
		res, err = ad.Apply(ctx, plan, s.backupDir)
	case "hiddify":
		cmds := paneltune.BuildHiddifyManagerCommands(plan)
		res = &paneltune.PanelApplyResult{
			OK:        true,
			PanelType: "hiddify",
			TargetURL: req.BaseURL,
			Message:   "Hiddify Panel uses server-side settings; run the generated command block via the VPS SSH tab:\n\n" + cmds,
		}
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "apply not supported for panel_type: " + kind})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error(), "result": res})
		return
	}
	backups, _ := paneltune.ListBackups(s.backupDir)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res, "backups": backups})
}

func (s *Server) handlePanelRollback(w http.ResponseWriter, r *http.Request) {
	var req panelActionReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	cleanBak := filepath.Clean(strings.TrimSpace(req.BackupPath))
	if !strings.HasPrefix(cleanBak, filepath.Clean(s.backupDir)) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "backup path outside backups directory"})
		return
	}
	rec, err := paneltune.LoadBackup(cleanBak)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()
	var res *paneltune.PanelApplyResult
	switch rec.PanelType {
	case "3x-ui":
		ad := &paneltune.ThreeXUIAdapter{
			BaseURL:       nonEmptyLocal(req.BaseURL, rec.TargetURL),
			Username:      req.Username,
			Password:      req.Password,
			TwoFactorCode: req.TwoFactorCode,
			SessionCookie: req.SessionCookie,
			InsecureTLS:   req.InsecureTLS,
		}
		res, err = ad.Rollback(ctx, cleanBak)
	case "marzban", "marzneshin", "pasarguard":
		ad := &paneltune.MarzbanAdapter{
			PanelKind:   rec.PanelType,
			BaseURL:     nonEmptyLocal(req.BaseURL, rec.TargetURL),
			Username:    req.Username,
			Password:    req.Password,
			BearerToken: req.Token,
			InsecureTLS: req.InsecureTLS,
		}
		res, err = ad.Rollback(ctx, cleanBak)
	default:
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported backup panel type: " + rec.PanelType})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "result": res})
}

func (s *Server) handleSubOptimize(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Input       string              `json:"input"`
		InsecureTLS bool                `json:"insecure_tls"`
		Plan        *paneltune.TunePlan `json:"plan"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	plan := s.resolvePlan(req.Plan)
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	bundle, err := paneltune.OptimizeSubscriptionOrConfig(ctx, req.Input, plan, req.InsecureTLS)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "bundle": bundle})
}

func (s *Server) handleVPSScript(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Plan    *paneltune.TunePlan      `json:"plan"`
		Options paneltune.VPSTuneOptions `json:"options"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	plan := s.resolvePlan(req.Plan)
	script := paneltune.BuildVPSTuneScript(plan, req.Options)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "script": script})
}

func (s *Server) handleVPSSSHRun(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Plan    *paneltune.TunePlan      `json:"plan"`
		Options paneltune.VPSTuneOptions `json:"options"`
		SSH     paneltune.SSHOptions     `json:"ssh"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	plan := s.resolvePlan(req.Plan)
	script := paneltune.BuildVPSTuneScript(plan, req.Options)
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	out, err := paneltune.RunVPSTuneOverSSH(ctx, req.SSH, script)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error(), "output": out})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "output": out})
}

func (s *Server) handleDesktopShortcut(w http.ResponseWriter, r *http.Request) {
	path, err := CreateDesktopShortcut("")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "path": path})
}

func nonEmptyLocal(v, fb string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return fb
	}
	return v
}

func Run(ctx context.Context, opts Options) error {
	srv, err := NewServer(opts)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", opts.Addr)
	if err != nil {
		return err
	}
	bound := ln.Addr().String()
	urlStr := "http://" + bound + "/"
	httpSrv := &http.Server{
		Handler:           srv.Handler(bound),
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Printf("%s Desktop Studio v%s (%s) listening on %s\n", filternet.AppName, filternet.Version, filternet.Brand, urlStr)
	if !opts.NoLaunch {
		if lErr := LaunchDesktopWindow(urlStr); lErr != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Desktop launch note: %v\n", lErr)
		}
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- httpSrv.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
		return nil
	case e := <-errCh:
		if e == http.ErrServerClosed {
			return nil
		}
		return e
	}
}
