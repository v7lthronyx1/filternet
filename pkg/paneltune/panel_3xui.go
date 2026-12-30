package paneltune

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

type ThreeXUIAdapter struct {
	BaseURL       string
	Username      string
	Password      string
	TwoFactorCode string
	SessionCookie string
	InsecureTLS   bool
	RebindPort443 bool
	client        *http.Client
	loggedIn      bool
}

type threeXUISnapshot struct {
	ModifiedInbounds []map[string]any `json:"modified_inbounds"`
	OriginalInbounds []map[string]any `json:"original_inbounds"`
	OriginalXray     string           `json:"original_xray"`
	ModifiedXray     string           `json:"modified_xray"`
	XrayChanged      bool             `json:"xray_changed"`
}

func (a *ThreeXUIAdapter) base() string {
	return strings.TrimRight(strings.TrimSpace(a.BaseURL), "/")
}

func (a *ThreeXUIAdapter) httpClient() *http.Client {
	if a.client != nil {
		return a.client
	}
	jar, _ := cookiejar.New(nil)
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: a.InsecureTLS},
	}
	a.client = &http.Client{
		Jar:       jar,
		Transport: tr,
		Timeout:   20 * time.Second,
	}
	return a.client
}

func (a *ThreeXUIAdapter) applyHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/json")
	if strings.TrimSpace(a.SessionCookie) != "" {
		req.Header.Set("Cookie", strings.TrimSpace(a.SessionCookie))
	}
}

func (a *ThreeXUIAdapter) Login(ctx context.Context) error {
	if a.base() == "" {
		return fmt.Errorf("3x-ui base URL is required")
	}
	if strings.TrimSpace(a.SessionCookie) != "" {
		a.loggedIn = true
		return nil
	}
	if a.loggedIn {
		return nil
	}
	payload := map[string]string{
		"username": a.Username,
		"password": a.Password,
	}
	if strings.TrimSpace(a.TwoFactorCode) != "" {
		payload["twoFactorCode"] = strings.TrimSpace(a.TwoFactorCode)
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base()+"/login", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("3x-ui login failed: %w", err)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusUnsupportedMediaType || resp.StatusCode == http.StatusBadRequest {
		form := url.Values{}
		form.Set("username", a.Username)
		form.Set("password", a.Password)
		if strings.TrimSpace(a.TwoFactorCode) != "" {
			form.Set("twoFactorCode", strings.TrimSpace(a.TwoFactorCode))
		}
		req2, err2 := http.NewRequestWithContext(ctx, http.MethodPost, a.base()+"/login", strings.NewReader(form.Encode()))
		if err2 != nil {
			return err2
		}
		req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req2.Header.Set("Accept", "application/json")
		resp2, err2 := a.httpClient().Do(req2)
		if err2 != nil {
			return fmt.Errorf("3x-ui form login failed: %w", err2)
		}
		body, _ = io.ReadAll(io.LimitReader(resp2.Body, 1<<20))
		resp = resp2
		_ = resp2.Body.Close()
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("3x-ui login HTTP %d", resp.StatusCode)
	}
	var env struct {
		Success bool   `json:"success"`
		Msg     string `json:"msg"`
	}
	if err := json.Unmarshal(body, &env); err == nil && !env.Success {
		return fmt.Errorf("3x-ui login rejected: %s", nonEmptyStr(env.Msg, "invalid credentials"))
	}
	a.loggedIn = true
	return nil
}

func (a *ThreeXUIAdapter) fetchInbounds(ctx context.Context) ([]map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base()+"/panel/api/inbounds/list", nil)
	if err != nil {
		return nil, err
	}
	a.applyHeaders(req)
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("3x-ui inbounds HTTP %d", resp.StatusCode)
	}
	var env struct {
		Success bool             `json:"success"`
		Msg     string           `json:"msg"`
		Obj     []map[string]any `json:"obj"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("3x-ui inbounds parse: %w", err)
	}
	if !env.Success {
		return nil, fmt.Errorf("3x-ui inbounds error: %s", env.Msg)
	}
	return env.Obj, nil
}

func (a *ThreeXUIAdapter) fetchXrayTemplate(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base()+"/panel/api/xray/", nil)
	if err != nil {
		return "", err
	}
	a.applyHeaders(req)
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return "", err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotFound {
		req2, err2 := http.NewRequestWithContext(ctx, http.MethodGet, a.base()+"/panel/api/xray/", nil)
		if err2 != nil {
			return "", err2
		}
		a.applyHeaders(req2)
		resp2, err2 := a.httpClient().Do(req2)
		if err2 != nil {
			return "", err2
		}
		body, _ = io.ReadAll(io.LimitReader(resp2.Body, 8<<20))
		resp = resp2
		_ = resp2.Body.Close()
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("3x-ui xray template HTTP %d", resp.StatusCode)
	}
	var env struct {
		Success bool            `json:"success"`
		Msg     string          `json:"msg"`
		Obj     json.RawMessage `json:"obj"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return "", fmt.Errorf("3x-ui xray template parse: %w", err)
	}
	if !env.Success {
		return "", fmt.Errorf("3x-ui xray template error: %s", env.Msg)
	}
	var objStr string
	if err := json.Unmarshal(env.Obj, &objStr); err == nil {
		var nested struct {
			XraySetting json.RawMessage `json:"xraySetting"`
		}
		if nErr := json.Unmarshal([]byte(objStr), &nested); nErr == nil && len(nested.XraySetting) > 0 {
			return unwrapRawJSONString(nested.XraySetting), nil
		}
		return objStr, nil
	}
	var objMap struct {
		XraySetting json.RawMessage `json:"xraySetting"`
	}
	if err := json.Unmarshal(env.Obj, &objMap); err == nil && len(objMap.XraySetting) > 0 {
		return unwrapRawJSONString(objMap.XraySetting), nil
	}
	return string(env.Obj), nil
}

func unwrapRawJSONString(raw json.RawMessage) string {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return string(raw)
}

func cloneMap(src map[string]any) map[string]any {
	b, _ := json.Marshal(src)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	return out
}

func (a *ThreeXUIAdapter) Preview(ctx context.Context, plan TunePlan) (*PanelPreview, error) {
	if err := a.Login(ctx); err != nil {
		return nil, err
	}
	inbounds, err := a.fetchInbounds(ctx)
	if err != nil {
		return nil, err
	}
	xrayRaw, xrayErr := a.fetchXrayTemplate(ctx)

	snap := threeXUISnapshot{
		OriginalXray: xrayRaw,
	}
	var changes []string
	var beforeParts []string
	var afterParts []string
	firstRebound := false

	for _, orig := range inbounds {
		mod := cloneMap(orig)
		proto, _ := mod["protocol"].(string)
		idVal, _ := numberToInt(mod["id"])
		remark, _ := mod["remark"].(string)
		label := fmt.Sprintf("inbound#%d(%s)", idVal, nonEmptyStr(remark, proto))
		if strings.EqualFold(proto, "vless") {
			streamRaw := mod["streamSettings"]
			var streamMap map[string]any
			wasString := false
			switch sv := streamRaw.(type) {
			case string:
				wasString = true
				_ = json.Unmarshal([]byte(sv), &streamMap)
			case map[string]any:
				streamMap = cloneMap(sv)
			}
			if streamMap != nil {
				ch := patchStreamRealityMap(streamMap, plan, label)
				if a.RebindPort443 && plan.ForcePort443 && !firstRebound {
					sec, _ := streamMap["security"].(string)
					if strings.EqualFold(sec, "reality") {
						if pNum, pOK := numberToInt(mod["port"]); !pOK || pNum != 443 {
							mod["port"] = 443
							ch = append(ch, fmt.Sprintf("%s: port -> 443", label))
						}
						firstRebound = true
					}
				}
				if len(ch) > 0 {
					if wasString {
						sb, _ := json.MarshalIndent(streamMap, "", "  ")
						mod["streamSettings"] = string(sb)
					} else {
						mod["streamSettings"] = streamMap
					}
					changes = append(changes, ch...)
					snap.OriginalInbounds = append(snap.OriginalInbounds, orig)
					snap.ModifiedInbounds = append(snap.ModifiedInbounds, mod)
				}
			}
		}
	}

	beforeView := map[string]any{"inbounds": snap.OriginalInbounds}
	afterView := map[string]any{"inbounds": snap.ModifiedInbounds}
	if xrayErr == nil && strings.TrimSpace(xrayRaw) != "" {
		var xrayCfg map[string]any
		if uErr := json.Unmarshal([]byte(xrayRaw), &xrayCfg); uErr == nil && xrayCfg != nil {
			origCopy := cloneMap(xrayCfg)
			xch := PatchXrayConfigMap(xrayCfg, plan, false)
			if len(xch) > 0 {
				modBytes, _ := json.MarshalIndent(xrayCfg, "", "  ")
				snap.ModifiedXray = string(modBytes)
				snap.XrayChanged = true
				changes = append(changes, xch...)
				beforeView["xray_template"] = origCopy
				afterView["xray_template"] = xrayCfg
			}
		}
	}
	_ = beforeParts
	_ = afterParts

	bJSON, _ := json.MarshalIndent(beforeView, "", "  ")
	aJSON, _ := json.MarshalIndent(afterView, "", "  ")
	diff := UnifiedTextDiff("3x-ui-config.json", string(bJSON), string(aJSON))

	return &PanelPreview{
		PanelType:      "3x-ui",
		TargetURL:      a.base(),
		Connected:      true,
		ServerInfo:     map[string]any{"inbounds_total": len(inbounds), "inbounds_to_update": len(snap.ModifiedInbounds), "xray_template_found": xrayErr == nil},
		BeforeJSON:     string(bJSON),
		AfterJSON:      string(aJSON),
		DiffText:       diff,
		SummaryChanges: changes,
		Snapshot:       snap,
	}, nil
}

func (a *ThreeXUIAdapter) updateInbound(ctx context.Context, inb map[string]any) error {
	idVal, ok := numberToInt(inb["id"])
	if !ok {
		return fmt.Errorf("missing inbound id")
	}
	raw, _ := json.Marshal(inb)
	endpoint := fmt.Sprintf("%s/panel/api/inbounds/update/%d", a.base(), idVal)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	a.applyHeaders(req)
	req.Header.Set("Content-Type", "application/json")
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("3x-ui update inbound %d HTTP %d", idVal, resp.StatusCode)
	}
	var env struct {
		Success bool   `json:"success"`
		Msg     string `json:"msg"`
	}
	if err := json.Unmarshal(body, &env); err == nil && !env.Success {
		return fmt.Errorf("3x-ui update inbound %d: %s", idVal, env.Msg)
	}
	return nil
}

func (a *ThreeXUIAdapter) updateXrayTemplate(ctx context.Context, xrayJSON string) error {
	form := url.Values{}
	form.Set("xraySetting", xrayJSON)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base()+"/panel/api/xray/update", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	a.applyHeaders(req)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("3x-ui xray update HTTP %d", resp.StatusCode)
	}
	var env struct {
		Success bool   `json:"success"`
		Msg     string `json:"msg"`
	}
	if err := json.Unmarshal(body, &env); err == nil && !env.Success {
		return fmt.Errorf("3x-ui xray update: %s", env.Msg)
	}
	return nil
}

func (a *ThreeXUIAdapter) restartXray(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base()+"/panel/api/server/restartXrayService", nil)
	if err != nil {
		return false
	}
	a.applyHeaders(req)
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode < 400
}

func (a *ThreeXUIAdapter) Apply(ctx context.Context, plan TunePlan, backupDir string) (*PanelApplyResult, error) {
	prev, err := a.Preview(ctx, plan)
	if err != nil {
		return nil, err
	}
	snap, ok := prev.Snapshot.(threeXUISnapshot)
	if !ok {
		return nil, fmt.Errorf("invalid 3x-ui snapshot")
	}
	if len(snap.ModifiedInbounds) == 0 && !snap.XrayChanged {
		return &PanelApplyResult{
			OK:        true,
			PanelType: "3x-ui",
			TargetURL: a.base(),
			Message:   "No changes required; panel already matches the tune plan.",
		}, nil
	}
	backupPath, err := SaveBackup(backupDir, "3x-ui", a.base(), snap)
	if err != nil {
		return nil, fmt.Errorf("save backup: %w", err)
	}
	for _, inb := range snap.ModifiedInbounds {
		if uErr := a.updateInbound(ctx, inb); uErr != nil {
			return &PanelApplyResult{
				OK:         false,
				PanelType:  "3x-ui",
				TargetURL:  a.base(),
				BackupPath: backupPath,
				Message:    uErr.Error(),
			}, uErr
		}
	}
	if snap.XrayChanged {
		if uErr := a.updateXrayTemplate(ctx, snap.ModifiedXray); uErr != nil {
			return &PanelApplyResult{
				OK:         false,
				PanelType:  "3x-ui",
				TargetURL:  a.base(),
				BackupPath: backupPath,
				Message:    uErr.Error(),
			}, uErr
		}
	}
	restarted := a.restartXray(ctx)
	return &PanelApplyResult{
		OK:             true,
		PanelType:      "3x-ui",
		TargetURL:      a.base(),
		BackupPath:     backupPath,
		Restarted:      restarted,
		SummaryChanges: prev.SummaryChanges,
		Message:        fmt.Sprintf("Applied %d change(s) to 3x-ui and saved backup.", len(prev.SummaryChanges)),
	}, nil
}

func (a *ThreeXUIAdapter) Rollback(ctx context.Context, backupPath string) (*PanelApplyResult, error) {
	rec, err := LoadBackup(backupPath)
	if err != nil {
		return nil, err
	}
	var snap threeXUISnapshot
	if err := json.Unmarshal(rec.Payload, &snap); err != nil {
		return nil, err
	}
	if err := a.Login(ctx); err != nil {
		return nil, err
	}
	for _, inb := range snap.OriginalInbounds {
		if uErr := a.updateInbound(ctx, inb); uErr != nil {
			return nil, uErr
		}
	}
	if snap.XrayChanged && snap.OriginalXray != "" {
		if uErr := a.updateXrayTemplate(ctx, snap.OriginalXray); uErr != nil {
			return nil, uErr
		}
	}
	restarted := a.restartXray(ctx)
	return &PanelApplyResult{
		OK:         true,
		PanelType:  "3x-ui",
		TargetURL:  a.base(),
		BackupPath: backupPath,
		Restarted:  restarted,
		Message:    "Rolled back 3x-ui inbounds and Xray template from backup.",
	}, nil
}
