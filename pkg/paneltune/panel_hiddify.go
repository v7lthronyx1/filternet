package paneltune

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type HiddifyAdapter struct {
	BaseURL     string
	APIKey      string
	InsecureTLS bool
	client      *http.Client
}

func (a *HiddifyAdapter) base() string {
	return strings.TrimRight(strings.TrimSpace(a.BaseURL), "/")
}

func (a *HiddifyAdapter) httpClient() *http.Client {
	if a.client != nil {
		return a.client
	}
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: a.InsecureTLS},
	}
	a.client = &http.Client{Transport: tr, Timeout: 20 * time.Second}
	return a.client
}

func (a *HiddifyAdapter) getJSON(ctx context.Context, path string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base()+path, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/json")
	if strings.TrimSpace(a.APIKey) != "" {
		req.Header.Set("Hiddify-API-Key", strings.TrimSpace(a.APIKey))
	}
	resp, err := a.httpClient().Do(req)
	if err != nil {
		return 0, nil, err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	_ = resp.Body.Close()
	return resp.StatusCode, body, nil
}

func BuildHiddifyManagerCommands(plan TunePlan) string {
	fragEnable := "false"
	if plan.FragmentEnabled {
		fragEnable = "true"
	}
	muxEnable := "false"
	if plan.EnableMux {
		muxEnable = "true"
	}
	lines := []string{
		"cd /opt/hiddify-manager/hiddify-panel",
		fmt.Sprintf("python3 -m hiddifypanel set-setting -k tls_fragment_enable -v %s", fragEnable),
		fmt.Sprintf("python3 -m hiddifypanel set-setting -k tls_fragment_size -v %s", nonEmptyStr(plan.FragmentLength, "10-20")),
		fmt.Sprintf("python3 -m hiddifypanel set-setting -k tls_fragment_sleep -v %s", nonEmptyStr(plan.FragmentInterval, "10-20")),
		fmt.Sprintf("python3 -m hiddifypanel set-setting -k mux_enable -v %s", muxEnable),
	}
	if plan.EnableMux {
		lines = append(lines, "python3 -m hiddifypanel set-setting -k mux_protocol -v h2mux")
		lines = append(lines, fmt.Sprintf("python3 -m hiddifypanel set-setting -k mux_max_connections -v %d", plan.MuxConcurrency))
	}
	if plan.DisableUDPTransports {
		lines = append(lines, "python3 -m hiddifypanel set-setting -k hysteria_enable -v false")
		lines = append(lines, "python3 -m hiddifypanel set-setting -k tuic_enable -v false")
	}
	lines = append(lines, "if command -v hiddify >/dev/null 2>&1; then hiddify apply; elif [ -x /opt/hiddify-manager/apply_configs.sh ]; then /opt/hiddify-manager/apply_configs.sh; fi")
	return strings.Join(lines, "\n") + "\n"
}

func extractHiddifyLinks(body []byte) []string {
	var arr []map[string]any
	if err := json.Unmarshal(body, &arr); err == nil && len(arr) > 0 {
		var links []string
		for _, item := range arr {
			if lnk, ok := item["link"].(string); ok && strings.Contains(lnk, "://") {
				links = append(links, lnk)
			}
		}
		return links
	}
	var obj map[string]any
	if err := json.Unmarshal(body, &obj); err == nil {
		if list, ok := obj["configs"].([]any); ok {
			var links []string
			for _, raw := range list {
				if m, ok := raw.(map[string]any); ok {
					if lnk, ok := m["link"].(string); ok && strings.Contains(lnk, "://") {
						links = append(links, lnk)
					}
				}
			}
			return links
		}
	}
	return nil
}

func (a *HiddifyAdapter) Preview(ctx context.Context, plan TunePlan) (*PanelPreview, error) {
	if a.base() == "" {
		return nil, fmt.Errorf("hiddify base URL is required")
	}
	info := map[string]any{}
	connected := false
	var changes []string
	var userLinks []string

	if stCode, body, err := a.getJSON(ctx, "/api/v2/admin/server_status/"); err == nil && stCode < 400 {
		connected = true
		var parsed map[string]any
		if json.Unmarshal(body, &parsed) == nil {
			info["server_status"] = parsed
		}
		changes = append(changes, "Admin server_status reachable via Hiddify-API-Key")
	}
	if stCode, body, err := a.getJSON(ctx, "/api/v2/panel/info/"); err == nil && stCode < 400 {
		connected = true
		var parsed map[string]any
		if json.Unmarshal(body, &parsed) == nil {
			info["panel_info"] = parsed
		}
	}
	if stCode, body, err := a.getJSON(ctx, "/api/v2/admin/user/"); err == nil && stCode < 400 {
		connected = true
		var users []map[string]any
		if json.Unmarshal(body, &users) == nil {
			info["users_count"] = len(users)
			changes = append(changes, fmt.Sprintf("Found %d user(s) via Hiddify Admin API", len(users)))
		}
	}
	if stCode, body, err := a.getJSON(ctx, "/api/v2/user/all-configs/"); err == nil && stCode < 400 {
		connected = true
		userLinks = extractHiddifyLinks(body)
		info["user_configs_count"] = len(userLinks)
		if len(userLinks) > 0 {
			changes = append(changes, fmt.Sprintf("Fetched %d user config link(s) from all-configs API", len(userLinks)))
		}
	}
	if !connected {
		return nil, fmt.Errorf("could not reach Hiddify Panel API at %s (verify admin/user proxy path and Hiddify-API-Key)", a.base())
	}

	cmds := BuildHiddifyManagerCommands(plan)
	changes = append(changes,
		fmt.Sprintf("Server command prepared: tls_fragment=%v (%s)", plan.FragmentEnabled, plan.FragmentRule()),
		fmt.Sprintf("Server command prepared: mux=%v (concurrency %d)", plan.EnableMux, plan.MuxConcurrency),
	)
	if plan.DisableUDPTransports {
		changes = append(changes, "Server command prepared: disable hysteria/tuic while UDP/QUIC is blocked")
	}

	beforeView := map[string]any{"panel_url": a.base(), "server_info": info}
	afterView := map[string]any{
		"panel_url":           a.base(),
		"tls_fragment_enable": plan.FragmentEnabled,
		"tls_fragment_size":   nonEmptyStr(plan.FragmentLength, "10-20"),
		"tls_fragment_sleep":  nonEmptyStr(plan.FragmentInterval, "10-20"),
		"mux_enable":          plan.EnableMux,
		"mux_concurrency":     plan.MuxConcurrency,
		"primary_doh":         plan.PrimaryDoH,
		"reality_sni":         plan.RecommendedRealitySNI,
	}
	if len(userLinks) > 0 {
		if opt, oErr := OptimizeSubscriptionOrConfig(ctx, strings.Join(userLinks, "\n"), plan, a.InsecureTLS); oErr == nil {
			userLinks = opt.OptimizedLinks
			afterView["optimized_links_count"] = len(opt.OptimizedLinks)
			changes = append(changes, opt.Changes...)
		}
	}
	bJSON, _ := json.MarshalIndent(beforeView, "", "  ")
	aJSON, _ := json.MarshalIndent(afterView, "", "  ")

	return &PanelPreview{
		PanelType:      "hiddify",
		TargetURL:      a.base(),
		Connected:      true,
		ServerInfo:     info,
		BeforeJSON:     string(bJSON),
		AfterJSON:      string(aJSON),
		DiffText:       UnifiedTextDiff("hiddify-settings.json", string(bJSON), string(aJSON)),
		SummaryChanges: changes,
		ApplyCommands:  cmds,
		UserConfigs:    userLinks,
	}, nil
}
