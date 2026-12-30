package paneltune

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type MarzbanAdapter struct {
	PanelKind     string
	BaseURL       string
	Username      string
	Password      string
	BearerToken   string
	BackendName   string
	InsecureTLS   bool
	RebindPort443 bool
	client        *http.Client
	token         string
}

type marzbanSnapshot struct {
	ConfigEndpoint string         `json:"config_endpoint"`
	OriginalConfig map[string]any `json:"original_config"`
	ModifiedConfig map[string]any `json:"modified_config"`
}

func (a *MarzbanAdapter) kind() string {
	k := strings.ToLower(strings.TrimSpace(a.PanelKind))
	if k == "" {
		return "marzban"
	}
	return k
}

func (a *MarzbanAdapter) base() string {
	return strings.TrimRight(strings.TrimSpace(a.BaseURL), "/")
}

func (a *MarzbanAdapter) httpClient() *http.Client {
	if a.client != nil {
		return a.client
	}
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: a.InsecureTLS},
	}
	a.client = &http.Client{Transport: tr, Timeout: 20 * time.Second}
	return a.client
}

func (a *MarzbanAdapter) Login(ctx context.Context) error {
	if a.base() == "" {
		return fmt.Errorf("%s base URL is required", a.kind())
	}
	if strings.TrimSpace(a.BearerToken) != "" {
		a.token = strings.TrimSpace(a.BearerToken)
		return nil
	}
	if a.token != "" {
		return nil
	}
	endpoints := []string{"/api/admin/token", "/api/admins/token"}
	if a.kind() == "marzneshin" || a.kind() == "pasarguard" {
		endpoints = []string{"/api/admins/token", "/api/admin/token"}
	}
	form := url.Values{}
	form.Set("grant_type", "password")
	form.Set("username", a.Username)
	form.Set("password", a.Password)

	var lastErr error
	for _, ep := range endpoints {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base()+ep, strings.NewReader(form.Encode()))
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		resp, err := a.httpClient().Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			lastErr = fmt.Errorf("%s HTTP 404", ep)
			continue
		}
		if resp.StatusCode >= 400 {
			return fmt.Errorf("%s login HTTP %d", a.kind(), resp.StatusCode)
		}
		var tok struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.Unmarshal(body, &tok); err != nil || tok.AccessToken == "" {
			lastErr = fmt.Errorf("%s token missing from response", a.kind())
			continue
		}
		a.token = tok.AccessToken
		return nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("%s login failed", a.kind())
	}
	return lastErr
}

func (a *MarzbanAdapter) resolveConfigEndpoint(ctx context.Context) (string, error) {
	if a.kind() != "marzneshin" {
		return "/api/core/config", nil
	}
	if strings.TrimSpace(a.BackendName) != "" {
		return "/api/backends/" + url.PathEscape(strings.TrimSpace(a.BackendName)) + "/config", nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base()+"/api/backends", nil)
	if err != nil {
		return "/api/core/config", nil
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Accept", "application/json")
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return "/api/core/config", nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "/api/core/config", nil
	}
	var list []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &list); err == nil && len(list) > 0 {
		chosen := list[0].Name
		for _, item := range list {
			if strings.Contains(strings.ToLower(item.Name), "xray") {
				chosen = item.Name
				break
			}
		}
		if chosen != "" {
			return "/api/backends/" + url.PathEscape(chosen) + "/config", nil
		}
	}
	return "/api/core/config", nil
}

func (a *MarzbanAdapter) fetchConfig(ctx context.Context, endpoint string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base()+endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Accept", "application/json")
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("%s GET %s HTTP %d", a.kind(), endpoint, resp.StatusCode)
	}
	var cfg map[string]any
	if err := json.Unmarshal(body, &cfg); err != nil {
		return nil, fmt.Errorf("%s config parse: %w", a.kind(), err)
	}
	return cfg, nil
}

func (a *MarzbanAdapter) putConfig(ctx context.Context, endpoint string, cfg map[string]any) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, a.base()+endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%s PUT %s HTTP %d", a.kind(), endpoint, resp.StatusCode)
	}
	return nil
}

func (a *MarzbanAdapter) restartCore(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base()+"/api/core/restart", nil)
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode < 400
}

func (a *MarzbanAdapter) Preview(ctx context.Context, plan TunePlan) (*PanelPreview, error) {
	if err := a.Login(ctx); err != nil {
		return nil, err
	}
	endpoint, err := a.resolveConfigEndpoint(ctx)
	if err != nil {
		return nil, err
	}
	origCfg, err := a.fetchConfig(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	modCfg := cloneMap(origCfg)
	var changes []string
	if _, hasType := modCfg["inbounds"].([]any); hasType && strings.Contains(strings.ToLower(endpoint), "sing") {
		changes = PatchSingBoxConfigMap(modCfg, plan)
	} else {
		changes = PatchXrayConfigMap(modCfg, plan, a.RebindPort443)
	}
	bJSON, _ := json.MarshalIndent(origCfg, "", "  ")
	aJSON, _ := json.MarshalIndent(modCfg, "", "  ")
	snap := marzbanSnapshot{
		ConfigEndpoint: endpoint,
		OriginalConfig: origCfg,
		ModifiedConfig: modCfg,
	}
	return &PanelPreview{
		PanelType:      a.kind(),
		TargetURL:      a.base(),
		Connected:      true,
		ServerInfo:     map[string]any{"config_endpoint": endpoint},
		BeforeJSON:     string(bJSON),
		AfterJSON:      string(aJSON),
		DiffText:       UnifiedTextDiff(a.kind()+"-config.json", string(bJSON), string(aJSON)),
		SummaryChanges: changes,
		Snapshot:       snap,
	}, nil
}

func (a *MarzbanAdapter) Apply(ctx context.Context, plan TunePlan, backupDir string) (*PanelApplyResult, error) {
	prev, err := a.Preview(ctx, plan)
	if err != nil {
		return nil, err
	}
	snap, ok := prev.Snapshot.(marzbanSnapshot)
	if !ok {
		return nil, fmt.Errorf("invalid %s snapshot", a.kind())
	}
	backupPath, err := SaveBackup(backupDir, a.kind(), a.base(), snap)
	if err != nil {
		return nil, fmt.Errorf("save backup: %w", err)
	}
	if err := a.putConfig(ctx, snap.ConfigEndpoint, snap.ModifiedConfig); err != nil {
		return &PanelApplyResult{
			OK:         false,
			PanelType:  a.kind(),
			TargetURL:  a.base(),
			BackupPath: backupPath,
			Message:    err.Error(),
		}, err
	}
	restarted := a.restartCore(ctx)
	return &PanelApplyResult{
		OK:             true,
		PanelType:      a.kind(),
		TargetURL:      a.base(),
		BackupPath:     backupPath,
		Restarted:      restarted,
		SummaryChanges: prev.SummaryChanges,
		Message:        fmt.Sprintf("Updated %s (%s) and saved backup.", a.kind(), snap.ConfigEndpoint),
	}, nil
}

func (a *MarzbanAdapter) Rollback(ctx context.Context, backupPath string) (*PanelApplyResult, error) {
	rec, err := LoadBackup(backupPath)
	if err != nil {
		return nil, err
	}
	var snap marzbanSnapshot
	if err := json.Unmarshal(rec.Payload, &snap); err != nil {
		return nil, err
	}
	if err := a.Login(ctx); err != nil {
		return nil, err
	}
	if err := a.putConfig(ctx, nonEmptyStr(snap.ConfigEndpoint, "/api/core/config"), snap.OriginalConfig); err != nil {
		return nil, err
	}
	restarted := a.restartCore(ctx)
	return &PanelApplyResult{
		OK:         true,
		PanelType:  a.kind(),
		TargetURL:  a.base(),
		BackupPath: backupPath,
		Restarted:  restarted,
		Message:    fmt.Sprintf("Restored %s config from backup.", a.kind()),
	}, nil
}
