package studio

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

const maxHistoryItems = 400

type ReportHistoryItem struct {
	ID          string                        `json:"id"`
	Path        string                        `json:"path"`
	CreatedUTC  string                        `json:"created_utc"`
	Region      string                        `json:"region"`
	Operator    string                        `json:"operator,omitempty"`
	Verdict     string                        `json:"verdict"`
	Severity    string                        `json:"severity"`
	Score       int                           `json:"score"`
	Layers      filternet.LayerScoreBreakdown `json:"layers"`
	Probes      int                           `json:"probes"`
	Passed      int                           `json:"passed"`
	SpeedTested bool                          `json:"speed_tested"`
	DomMbps     float64                       `json:"dom_mbps"`
	IntlMbps    float64                       `json:"intl_mbps"`
}

type cachedHistoryItem struct {
	mod  time.Time
	size int64
	item ReportHistoryItem
}

func historyItem(path string, rep *filternet.Report) ReportHistoryItem {
	it := ReportHistoryItem{
		ID:          rep.ReportID,
		Path:        path,
		CreatedUTC:  rep.GeneratedAtUTC,
		Region:      rep.Region,
		Operator:    rep.OperatorLabel,
		Verdict:     rep.Summary.RootCauseVerdict,
		Severity:    rep.Summary.CensorshipSeverity,
		Score:       rep.Summary.HealthScore,
		Layers:      rep.Summary.LayerScores,
		Probes:      len(rep.DPI),
		SpeedTested: rep.Speedtest.Domestic.Provider != "" || rep.Speedtest.International.Provider != "",
		DomMbps:     rep.Speedtest.Domestic.DownloadMbps,
		IntlMbps:    rep.Speedtest.International.DownloadMbps,
	}
	for _, r := range rep.DPI {
		if r.OK {
			it.Passed++
		}
	}
	return it
}

func (s *Server) listHistory() []ReportHistoryItem {
	entries, err := os.ReadDir(s.reportsDir)
	if err != nil {
		return nil
	}
	s.histMu.Lock()
	defer s.histMu.Unlock()
	fresh := make(map[string]cachedHistoryItem, len(entries))
	var out []ReportHistoryItem
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		p := filepath.Join(s.reportsDir, e.Name())
		c, ok := s.histCache[p]
		if !ok || !c.mod.Equal(info.ModTime()) || c.size != info.Size() {
			rep, err := filternet.LoadReportJSON(p)
			if err != nil || rep.ReportID == "" {
				continue
			}
			c = cachedHistoryItem{mod: info.ModTime(), size: info.Size(), item: historyItem(p, rep)}
		}
		fresh[p] = c
		out = append(out, c.item)
	}
	s.histCache = fresh
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedUTC > out[j].CreatedUTC })
	if len(out) > maxHistoryItems {
		out = out[:maxHistoryItems]
	}
	return out
}

func pathInside(dir, p string) (string, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	absP, err := filepath.Abs(strings.TrimSpace(p))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absDir, absP)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("path is outside the allowed directory")
	}
	return absP, nil
}

func (s *Server) loadHistoryReport(p string) (*filternet.Report, error) {
	clean, err := pathInside(s.reportsDir, p)
	if err != nil {
		return nil, err
	}
	return filternet.LoadReportJSON(clean)
}

func (s *Server) deleteHistoryReport(p string) error {
	clean, err := pathInside(s.reportsDir, p)
	if err != nil {
		return err
	}
	if !strings.HasSuffix(clean, ".json") {
		return errors.New("not a saved report")
	}
	if err := os.Remove(clean); err != nil {
		return err
	}
	if err := os.Remove(strings.TrimSuffix(clean, ".json") + ".html"); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func fileToken(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		return '_'
	}, clip(s, 60))
}

func parseReport(raw []byte) (*filternet.Report, error) {
	var rep filternet.Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		return nil, fmt.Errorf("invalid report JSON: %w", err)
	}
	if rep.ReportID == "" || (len(rep.DPI) == 0 && len(rep.DNS) == 0 && rep.Summary.RootCauseVerdict == "") {
		return nil, errors.New("this JSON file is not a FilterNet report")
	}
	if len(rep.DNS) > 0 || len(rep.DPI) > 0 || len(rep.Fastly) > 0 {
		rep.Summary = filternet.BuildDiagnosisSummary(&rep)
	}
	return &rep, nil
}

func (s *Server) storeImported(rep *filternet.Report) (string, error) {
	for _, it := range s.listHistory() {
		if it.ID == rep.ReportID && it.CreatedUTC == rep.GeneratedAtUTC {
			return it.Path, nil
		}
	}
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(s.reportsDir, 0o700); err != nil {
		return "", err
	}
	p := filepath.Join(s.reportsDir, fmt.Sprintf("imported-%s-%s.json", fileToken(rep.ReportID), fileToken(rep.GeneratedAtUTC)))
	return p, os.WriteFile(p, raw, 0o600)
}
