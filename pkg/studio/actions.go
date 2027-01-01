package studio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/paneltune"
)

const maxSitesPerCheck = 20

var errScanBusy = errors.New("a scan is already running")

type scanResult struct {
	Report   *filternet.Report
	Plan     paneltune.TunePlan
	JSONPath string
	HTMLPath string
}

func (s *Server) runScan(parent context.Context, cfg ScanSettings, lang string, keepHTML bool,
	onProgress func(filternet.Progress), onPartial func(string, *filternet.Report)) (*scanResult, error) {
	s.mu.Lock()
	if s.scanBusy {
		s.mu.Unlock()
		return nil, errScanBusy
	}
	ctx, cancel := context.WithTimeout(parent, 160*time.Second)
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

	region := filternet.NormalizeRegion(cfg.Region)
	base, err := s.reports.NewBase(region)
	if err != nil {
		return nil, err
	}
	htmlPath := ""
	if keepHTML {
		htmlPath = base + ".html"
	}
	rep, err := filternet.Run(ctx, filternet.Options{
		OutputHTMLPath: htmlPath,
		OutputJSONPath: base + ".json",
		Lang:           lang,
		Region:         region,
		InterfaceName:  strings.TrimSpace(cfg.Iface),
		RedactIP:       !cfg.ShowIP,
		Quick:          cfg.Quick,
		SkipSpeedtest:  cfg.NoSpeed,
		OperatorLabel:  clip(strings.TrimSpace(cfg.Operator), 80),
		OnProgress:     onProgress,
		OnPartial:      onPartial,
	})
	if err != nil {
		return nil, err
	}
	return &scanResult{Report: rep, Plan: paneltune.DeriveTunePlan(rep), JSONPath: base + ".json", HTMLPath: htmlPath}, nil
}

func publicDPI(in map[string]filternet.TLSResult) map[string]filternet.TLSResult {
	out := make(map[string]filternet.TLSResult, len(in))
	for k, r := range in {
		r.Error = ""
		out[k] = r
	}
	return out
}

func (s *Server) currentSettings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.settings
}

func readJSON(w http.ResponseWriter, r *http.Request, limit int64, into any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, limit)).Decode(into); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return false
	}
	return true
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	s.setMu.Lock()
	defer s.setMu.Unlock()
	next := s.currentSettings()
	if !readJSON(w, r, 1<<16, &next) {
		return
	}
	next = next.normalized()
	s.mu.Lock()
	s.settings = next
	s.mu.Unlock()
	if err := saveSettings(s.setPath, next); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "settings": next})
}

func lineWriter(w http.ResponseWriter) func(any) {
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	enc := json.NewEncoder(w)
	fl, _ := w.(http.Flusher)
	return func(v any) {
		_ = enc.Encode(v)
		if fl != nil {
			fl.Flush()
		}
	}
}

func (s *Server) handleSiteCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domains []string `json:"domains"`
		Iface   string   `json:"iface"`
	}
	if !readJSON(w, r, 1<<16, &req) {
		return
	}
	var domains []string
	seen := map[string]bool{}
	for _, d := range req.Domains {
		if d = strings.TrimSpace(d); d != "" && !seen[d] {
			seen[d] = true
			domains = append(domains, d)
		}
	}
	if len(domains) == 0 || len(domains) > maxSitesPerCheck {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": fmt.Sprintf("enter between 1 and %d domains", maxSitesPerCheck)})
		return
	}
	pn, err := filternet.NewProbeNet(req.Iface, "", nil, nil)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 150*time.Second)
	defer cancel()
	send := lineWriter(w)
	filternet.CheckSites(ctx, pn, domains, func(i int, res filternet.SiteCheckResult) {
		send(map[string]any{"index": i, "result": res})
	})
}

func (s *Server) handleLinksTest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Input       string   `json:"input"`
		Links       []string `json:"links"`
		Iface       string   `json:"iface"`
		InsecureTLS bool     `json:"insecure_tls"`
	}
	if !readJSON(w, r, 8<<20, &req) {
		return
	}
	pn, err := filternet.NewProbeNet(req.Iface, "", nil, nil)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 150*time.Second)
	defer cancel()
	links := req.Links
	if len(links) == 0 {
		if links, err = paneltune.LoadLinks(ctx, req.Input, req.InsecureTLS); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
			return
		}
	}
	total := len(links)
	if total > paneltune.MaxProbeLinks {
		links = links[:paneltune.MaxProbeLinks]
	}
	send := lineWriter(w)
	eps := make([]map[string]any, len(links))
	for i, l := range links {
		ep, _ := paneltune.ParseLinkEndpoint(l)
		eps[i] = map[string]any{"link": l, "endpoint": ep}
	}
	send(map[string]any{"total": total, "links": eps})
	paneltune.ProbeLinks(ctx, pn, links, func(res paneltune.LinkProbeResult) {
		send(map[string]any{"result": res})
	})
}

func (s *Server) handleQR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text string `json:"text"`
	}
	if !readJSON(w, r, 1<<16, &req) {
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "nothing to encode"})
		return
	}
	m, err := EncodeQR(req.Text)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	rows := make([]string, len(m))
	for i, row := range m {
		b := make([]byte, len(row))
		for j, dark := range row {
			b[j] = '0'
			if dark {
				b[j] = '1'
			}
		}
		rows[i] = string(b)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "rows": rows})
}

func (s *Server) handleMonitor(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		var req struct {
			Active      bool         `json:"active"`
			IntervalMin int          `json:"interval_min"`
			Scan        ScanSettings `json:"scan"`
		}
		if !readJSON(w, r, 1<<16, &req) {
			return
		}
		if req.Active {
			cfg := Settings{Scan: req.Scan, Interval: req.IntervalMin}.normalized()
			s.startMonitor(cfg.Interval, cfg.Scan)
		} else {
			s.stopMonitor()
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "monitor": s.monitorSnapshot(), "history": s.reports.List()})
}

func (s *Server) handleReportDelete(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if !readJSON(w, r, 1<<16, &req) {
		return
	}
	if err := s.reports.Delete(req.Path); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "history": s.reports.List()})
}

func (s *Server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	force := r.Method == http.MethodPost
	if s.currentSettings().NoUpdateCheck && !force {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "enabled": false})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	info, err := s.updates.Check(ctx, force)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": filternet.CompactNetErr(err)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "enabled": true, "update": info})
}
