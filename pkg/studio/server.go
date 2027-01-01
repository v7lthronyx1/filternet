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
	"strings"
	"sync"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/history"
	"github.com/v7lthronyx1/filternet/pkg/paneltune"
	"github.com/v7lthronyx1/filternet/pkg/update"
)

type Options struct {
	Addr           string
	Lang           string
	NoLaunch       bool
	LoadReportPath string
	BackupDir      string
	ReportsDir     string
	SettingsPath   string
	UpdateURL      string
}

type IfaceInfo struct {
	Name string `json:"name"`
	IPv4 string `json:"ipv4"`
}

type Server struct {
	opts      Options
	token     string
	hostAddr  string
	reports   *history.Store
	updates   update.Checker
	backupDir string
	setPath   string
	setMu     sync.Mutex
	baseCtx   context.Context

	mu         sync.Mutex
	settings   Settings
	activeRep  *filternet.Report
	activePlan paneltune.TunePlan
	scanCancel context.CancelFunc
	scanBusy   bool
	mon        monitor
}

func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func NewServer(opts Options) (*Server, error) {
	if strings.TrimSpace(opts.Addr) == "" {
		opts.Addr = "127.0.0.1:0"
	}
	reports := history.Open(opts.ReportsDir)
	bakDir := strings.TrimSpace(opts.BackupDir)
	if bakDir == "" {
		bakDir = paneltune.DefaultBackupDir()
	}
	setPath := strings.TrimSpace(opts.SettingsPath)
	if setPath == "" {
		setPath = filepath.Join(filepath.Dir(reports.Dir), "studio.json")
	}
	settings := loadSettings(setPath)
	if opts.Lang == "en" || opts.Lang == "fa" {
		settings.Lang = opts.Lang
	}
	s := &Server{
		opts:       opts,
		token:      newToken(),
		reports:    reports,
		updates:    update.Checker{URL: opts.UpdateURL, CachePath: filepath.Join(filepath.Dir(setPath), "update.json")},
		backupDir:  bakDir,
		setPath:    setPath,
		baseCtx:    context.Background(),
		settings:   settings,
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
	mux.HandleFunc("/app.css", s.handleAsset("text/css; charset=utf-8", studioCSS))
	mux.HandleFunc("/app.js", s.handleAsset("text/javascript; charset=utf-8", studioJS))
	mux.HandleFunc("/api/state", s.guardAPI(s.handleState))
	mux.HandleFunc("/api/settings", s.guardAPI(s.handleSettings))
	mux.HandleFunc("/api/site/check", s.guardAPI(s.handleSiteCheck))
	mux.HandleFunc("/api/links/test", s.guardAPI(s.handleLinksTest))
	mux.HandleFunc("/api/qr", s.guardAPI(s.handleQR))
	mux.HandleFunc("/api/monitor", s.guardAPI(s.handleMonitor))
	mux.HandleFunc("/api/update", s.guardAPI(s.handleUpdate))
	mux.HandleFunc("/api/report/delete", s.guardAPI(s.handleReportDelete))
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
	mux.HandleFunc("/api/vps/icmp-tunnel", s.guardAPI(s.handleVPSICMPTunnel))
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

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if !s.allowedHost(r.Host) {
		http.Error(w, "forbidden host", http.StatusForbidden)
		return
	}
	htmlBytes, err := renderStudioHTML(s.token, s.currentSettings())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", studioCSP)
	setAssetHeaders(w)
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
		"settings":   s.currentSettings(),
		"monitor":    s.monitorSnapshot(),
		"interfaces": detectIfaces(),
		"presets":    paneltune.AvailablePresets(),
		"history":    s.reports.List(),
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

	q := r.URL.Query()
	on := func(k string) bool { return q.Get(k) == "1" || q.Get(k) == "true" }
	lang := q.Get("lang")
	if lang != "en" && lang != "fa" {
		lang = s.currentSettings().Lang
	}
	res, err := s.runScan(r.Context(), ScanSettings{
		Region:   q.Get("region"),
		Iface:    q.Get("iface"),
		Operator: q.Get("operator"),
		Quick:    on("quick"),
		NoSpeed:  on("nospeed"),
		ShowIP:   q.Get("redact") == "0" || q.Get("redact") == "false",
	}, lang, true, func(p filternet.Progress) {
		writeSSE(w, flusher, "progress", p)
	}, func(stage string, rep *filternet.Report) {
		writeSSE(w, flusher, "partial", map[string]any{"stage": stage, "dpi": publicDPI(rep.DPI)})
	})
	if err != nil {
		writeSSE(w, flusher, "error", map[string]any{"error": err.Error()})
		return
	}
	s.mu.Lock()
	s.activeRep, s.activePlan = res.Report, res.Plan
	s.mu.Unlock()
	writeSSE(w, flusher, "done", map[string]any{
		"report":    res.Report,
		"plan":      res.Plan,
		"json_path": res.JSONPath,
		"html_path": res.HTMLPath,
		"history":   s.reports.List(),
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
	rep, err := history.ParseReport(raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if _, err := s.reports.Import(rep); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	plan := paneltune.DeriveTunePlan(rep)
	s.mu.Lock()
	s.activeRep = rep
	s.activePlan = plan
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "report": rep, "plan": plan, "history": s.reports.List()})
}

func (s *Server) handleReportLoad(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	rep, err := s.reports.Load(req.Path)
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
		OldPath string `json:"old_path"`
		NewPath string `json:"new_path"`
		Lang    string `json:"lang"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 24<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	read := func(path, text string) (*filternet.Report, error) {
		if strings.TrimSpace(path) != "" {
			return s.reports.Load(path)
		}
		return history.ParseReport([]byte(text))
	}
	oldRep, err := read(req.OldPath, req.OldText)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "old report: " + err.Error()})
		return
	}
	newRep, err := read(req.NewPath, req.NewText)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "new report: " + err.Error()})
		return
	}
	diff := filternet.CompareReports(oldRep, newRep)
	lang := req.Lang
	if lang != "fa" && lang != "en" {
		lang = s.currentSettings().Lang
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"diff": diff,
		"old":  history.NewItem("", oldRep),
		"new":  history.NewItem("", newRep),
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
	cleanBak, err := history.PathInside(s.backupDir, req.BackupPath)
	if err != nil {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": err.Error()})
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
	eps := make([]paneltune.LinkEndpoint, len(bundle.OptimizedLinks))
	for i, l := range bundle.OptimizedLinks {
		eps[i], _ = paneltune.ParseLinkEndpoint(l)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "bundle": bundle, "endpoints": eps})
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

func (s *Server) handleVPSICMPTunnel(w http.ResponseWriter, r *http.Request) {
	var cfg paneltune.ICMPTunnelConfig
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&cfg); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	bundle, err := paneltune.BuildICMPTunnelScripts(cfg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "bundle": bundle})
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
	srv.baseCtx = ctx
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
