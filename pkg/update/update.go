package update

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

const (
	LatestURL = filternet.RepoURL + "/releases/latest"
	MaxAge    = 24 * time.Hour
)

type Info struct {
	Current    string `json:"current"`
	Latest     string `json:"latest,omitempty"`
	Newer      bool   `json:"newer"`
	URL        string `json:"url"`
	CheckedUTC string `json:"checked_utc,omitempty"`
}

type Checker struct {
	URL       string
	CachePath string
	Client    *http.Client
}

func DefaultCachePath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "filternet", "update.json")
}

func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

func Newer(latest, current string) bool {
	l, ok1 := parseVersion(latest)
	c, ok2 := parseVersion(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func (c Checker) info(latest, checked string) Info {
	return Info{
		Current:    filternet.Version,
		Latest:     latest,
		Newer:      Newer(latest, filternet.Version),
		URL:        LatestURL,
		CheckedUTC: checked,
	}
}

func (c Checker) cached() (Info, time.Time, bool) {
	var saved struct {
		Latest     string `json:"latest"`
		CheckedUTC string `json:"checked_utc"`
	}
	raw, err := os.ReadFile(c.CachePath)
	if err != nil || json.Unmarshal(raw, &saved) != nil {
		return Info{}, time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339, saved.CheckedUTC)
	if _, ok := parseVersion(saved.Latest); err != nil || !ok {
		return Info{}, time.Time{}, false
	}
	return c.info(saved.Latest, saved.CheckedUTC), at, true
}

func (c Checker) save(info Info) {
	if c.CachePath == "" {
		return
	}
	raw, err := json.Marshal(map[string]string{"latest": info.Latest, "checked_utc": info.CheckedUTC})
	if err != nil || os.MkdirAll(filepath.Dir(c.CachePath), 0o700) != nil {
		return
	}
	_ = os.WriteFile(c.CachePath, raw, 0o600)
}

func (c Checker) Check(ctx context.Context, force bool) (Info, error) {
	if !force {
		if info, at, ok := c.cached(); ok {
			if age := time.Since(at); age >= 0 && age < MaxAge {
				return info, nil
			}
		}
	}
	url := c.URL
	if url == "" {
		url = LatestURL
	}
	base := http.DefaultTransport
	if c.Client != nil && c.Client.Transport != nil {
		base = c.Client.Transport
	}
	client := &http.Client{
		Transport:     base,
		Timeout:       20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return c.info("", ""), err
	}
	req.Header.Set("User-Agent", "FilterNet")
	resp, err := client.Do(req)
	if err != nil {
		return c.info("", ""), err
	}
	_ = resp.Body.Close()
	loc := resp.Header.Get("Location")
	i := strings.LastIndex(loc, "/tag/")
	if i < 0 {
		return c.info("", ""), errors.New("the release page did not name a version")
	}
	latest := strings.TrimPrefix(loc[i+len("/tag/"):], "v")
	if _, ok := parseVersion(latest); !ok {
		return c.info("", ""), errors.New("the release page did not name a version")
	}
	info := c.info(latest, time.Now().UTC().Format(time.RFC3339))
	c.save(info)
	return info, nil
}
