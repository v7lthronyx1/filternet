package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

const MaxItems = 400

type Item struct {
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

type cachedItem struct {
	mod  time.Time
	size int64
	item Item
}

type Store struct {
	Dir   string
	mu    sync.Mutex
	cache map[string]cachedItem
}

func DefaultDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(os.TempDir(), "filternet-reports")
	}
	return filepath.Join(home, ".config", "filternet", "reports")
}

func Open(dir string) *Store {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultDir()
	}
	return &Store{Dir: dir}
}

func NewItem(path string, rep *filternet.Report) Item {
	it := Item{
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

func (s *Store) NewBase(region string) (string, error) {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(s.Dir, fmt.Sprintf("filternet-%s-%s", region, time.Now().UTC().Format("20060102-150405"))), nil
}

func (s *Store) List() []Item {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	fresh := make(map[string]cachedItem, len(entries))
	var out []Item
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		p := filepath.Join(s.Dir, e.Name())
		c, ok := s.cache[p]
		if !ok || !c.mod.Equal(info.ModTime()) || c.size != info.Size() {
			rep, err := filternet.LoadReportJSON(p)
			if err != nil || rep.ReportID == "" {
				continue
			}
			c = cachedItem{mod: info.ModTime(), size: info.Size(), item: NewItem(p, rep)}
		}
		fresh[p] = c
		out = append(out, c.item)
	}
	s.cache = fresh
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedUTC > out[j].CreatedUTC })
	if len(out) > MaxItems {
		out = out[:MaxItems]
	}
	return out
}

func PathInside(dir, p string) (string, error) {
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

func (s *Store) Load(p string) (*filternet.Report, error) {
	clean, err := PathInside(s.Dir, p)
	if err != nil {
		return nil, err
	}
	return filternet.LoadReportJSON(clean)
}

func (s *Store) Delete(p string) error {
	clean, err := PathInside(s.Dir, p)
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
	r := []rune(s)
	if len(r) > 60 {
		r = r[:60]
	}
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' {
			return r
		}
		return '_'
	}, string(r))
}

func ParseReport(raw []byte) (*filternet.Report, error) {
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

func (s *Store) Import(rep *filternet.Report) (string, error) {
	for _, it := range s.List() {
		if it.ID == rep.ReportID && it.CreatedUTC == rep.GeneratedAtUTC {
			return it.Path, nil
		}
	}
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return "", err
	}
	p := filepath.Join(s.Dir, fmt.Sprintf("imported-%s-%s.json", fileToken(rep.ReportID), fileToken(rep.GeneratedAtUTC)))
	return p, os.WriteFile(p, raw, 0o600)
}

type Event struct {
	AtUTC      string   `json:"at_utc"`
	ReportPath string   `json:"report_path"`
	OldScore   int      `json:"old_score"`
	NewScore   int      `json:"new_score"`
	OldVerdict string   `json:"old_verdict"`
	NewVerdict string   `json:"new_verdict"`
	Added      []string `json:"added,omitempty"`
	Cleared    []string `json:"cleared,omitempty"`
	Gained     []string `json:"gained,omitempty"`
	Lost       []string `json:"lost,omitempty"`
}

func Notable(d filternet.ReportDiff) bool {
	delta := d.ScoreDelta
	if delta < 0 {
		delta = -delta
	}
	return d.OldVerdict != d.NewVerdict || delta >= 15 ||
		len(d.AddedFingerprints) > 0 || len(d.ClearedFingerprints) > 0
}

func Changed(prev, next *filternet.Report, path string) (Event, bool) {
	if prev == nil || next == nil {
		return Event{}, false
	}
	d := filternet.CompareReports(prev, next)
	if !Notable(d) {
		return Event{}, false
	}
	return Event{
		AtUTC: next.GeneratedAtUTC, ReportPath: path,
		OldScore: d.OldScore, NewScore: d.NewScore, OldVerdict: d.OldVerdict, NewVerdict: d.NewVerdict,
		Added: d.AddedFingerprints, Cleared: d.ClearedFingerprints, Gained: d.GainedEvasions, Lost: d.LostEvasions,
	}, true
}

func (s *Store) Save(rep *filternet.Report) (string, error) {
	raw, err := json.Marshal(rep)
	if err != nil {
		return "", err
	}
	base, err := s.NewBase(fileToken(rep.Region))
	if err != nil {
		return "", err
	}
	return base + ".json", os.WriteFile(base+".json", raw, 0o600)
}
