package studio

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

type Settings struct {
	Lang          string       `json:"lang,omitempty"`
	Theme         string       `json:"theme,omitempty"`
	Scan          ScanSettings `json:"scan"`
	Interval      int          `json:"monitor_interval_min,omitempty"`
	NoUpdateCheck bool         `json:"no_update_check,omitempty"`
}

type ScanSettings struct {
	Region   string `json:"region,omitempty"`
	Iface    string `json:"iface,omitempty"`
	Operator string `json:"operator,omitempty"`
	Quick    bool   `json:"quick"`
	NoSpeed  bool   `json:"nospeed"`
	ShowIP   bool   `json:"show_ip"`
}

func (s Settings) normalized() Settings {
	if s.Lang != "en" && s.Lang != "fa" {
		s.Lang = "fa"
	}
	if s.Theme != "light" && s.Theme != "dark" {
		s.Theme = "dark"
	}
	if s.Scan.Region == "" {
		s.Scan.Region = "ir"
	}
	s.Scan.Region = filternet.NormalizeRegion(s.Scan.Region)
	s.Scan.Operator = clip(s.Scan.Operator, 80)
	s.Scan.Iface = clip(s.Scan.Iface, 64)
	switch s.Interval {
	case 15, 30, 60, 180:
	default:
		s.Interval = 30
	}
	return s
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

func loadSettings(path string) Settings {
	var s Settings
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &s)
	}
	return s.normalized()
}

func saveSettings(path string, s Settings) error {
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
