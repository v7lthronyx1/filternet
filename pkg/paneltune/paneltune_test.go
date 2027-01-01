package paneltune

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

func TestDeriveTunePlanScenarios(t *testing.T) {
	mciRep := &filternet.Report{
		ReportID: "FN-MCI",
		Protocols: filternet.ProtocolSuite{
			RealitySNIs: []filternet.RealitySNIResult{
				{SNI: "cdn.jsdelivr.net", OK: true, TLS13: true, H2: true, RTTMs: 180},
				{SNI: "microsoft.com", OK: true, TLS13: true, H2: true, RTTMs: 210},
				{SNI: "dns.google", OK: false, Err: "TCP_RST_INJECTED"},
			},
		},
		Summary: filternet.DiagnosisSummary{
			RootCauseVerdict:       "ISP_CORE_FILTERING_CONFIRMED",
			HealthScore:            8,
			DPIProfile:             "MID_PATH_RST_INJECTOR",
			DPIFingerprint:         []string{"SNI_RESET_INJECTION", "ISP_ACCESS_HOP_LOSS_DEGRADATION", "INTL_UPLOAD_STALL_CHOKE", "TCP_SPLIT_2B_BLOCKED_REC_REQUIRED"},
			SNIResetConfirmed:      true,
			AccessBackboneDegraded: true,
			UploadStallDetected:    true,
			QUICBlocked:            true,
			UDPLargePacketDrop:     true,
			WorkingBareIPDoH:       []string{"https://9.9.9.9/dns-query", "https://8.8.8.8/dns-query"},
			FastlyStalledCount:     2,
			FastlyHealthyPOP:       "146.75.118.132",
		},
	}
	p := DeriveTunePlan(mciRep)
	if !p.FragmentEnabled || p.FragmentLength != "10-20" || p.FragmentInterval != "10-20" {
		t.Fatalf("unexpected MCI fragment plan: %+v", p)
	}
	if !p.EnableMux || !p.PreferXHTTP || !p.DisableUDPTransports || p.ClampMTU != 1280 {
		t.Fatalf("unexpected MCI transport flags: %+v", p)
	}
	if p.RecommendedRealitySNI != "cdn.jsdelivr.net" || p.PrimaryDoH != "https://9.9.9.9/dns-query" {
		t.Fatalf("unexpected MCI SNI/DoH: %+v", p)
	}
	if p.FastlyHealthyPOP != "146.75.118.132" {
		t.Fatalf("expected FastlyHealthyPOP set, got %q", p.FastlyHealthyPOP)
	}

	antiFragRep := &filternet.Report{
		ReportID: "FN-IRANCELL",
		Summary: filternet.DiagnosisSummary{
			RootCauseVerdict:     "ISP_CORE_FILTERING_CONFIRMED",
			AntiFragTrapDetected: true,
		},
	}
	ap := DeriveTunePlan(antiFragRep)
	if !ap.FragmentEnabled || ap.FragmentLength != "1-5" || ap.FragmentInterval != "5-15" {
		t.Fatalf("unexpected anti-frag plan: %+v", ap)
	}

	cleanRep := &filternet.Report{
		ReportID: "FN-CLEAN",
		Summary: filternet.DiagnosisSummary{
			RootCauseVerdict: "CLEAN_UNFILTERED_CONNECTION",
			HealthScore:      100,
		},
	}
	cp := DeriveTunePlan(cleanRep)
	if cp.FragmentEnabled || cp.EnableMux || cp.DisableUDPTransports || cp.ForcePort443 {
		t.Fatalf("clean path should keep aggressive options off: %+v", cp)
	}
}

func TestThreeXUIAdapterPreviewApplyRollback(t *testing.T) {
	var mu sync.Mutex
	inbounds := []map[string]any{
		{
			"id":             1,
			"port":           8443,
			"protocol":       "vless",
			"remark":         "reality-main",
			"streamSettings": `{"network":"tcp","security":"reality","realitySettings":{"dest":"dns.google:443","serverNames":["dns.google","example.com"]}}`,
		},
	}
	xrayTpl := `{"outbounds":[{"tag":"direct","protocol":"freedom"}],"dns":{"servers":["localhost"]}}`
	restarted := 0

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/login" && r.Method == http.MethodPost:
			http.SetCookie(w, &http.Cookie{Name: "3x-ui", Value: "tok123", Path: "/"})
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		case r.URL.Path == "/panel/api/inbounds/list":
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": inbounds})
		case r.URL.Path == "/panel/api/xray/":
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "obj": map[string]any{"xraySetting": xrayTpl}})
		case r.URL.Path == "/panel/api/inbounds/update/1" && r.Method == http.MethodPost:
			var updated map[string]any
			_ = json.NewDecoder(r.Body).Decode(&updated)
			inbounds[0] = updated
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		case r.URL.Path == "/panel/api/xray/update" && r.Method == http.MethodPost:
			_ = r.ParseForm()
			xrayTpl = r.FormValue("xraySetting")
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		case r.URL.Path == "/panel/api/server/restartXrayService" && r.Method == http.MethodPost:
			restarted++
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	plan := PresetTunePlan("mci-loss-2026")
	plan.ForcePort443 = true
	ad := &ThreeXUIAdapter{
		BaseURL:       srv.URL,
		Username:      "admin",
		Password:      "secret",
		RebindPort443: true,
	}
	ctx := context.Background()
	prev, err := ad.Preview(ctx, plan)
	if err != nil {
		t.Fatalf("Preview failed: %v", err)
	}
	if !strings.Contains(prev.DiffText, "cdn.jsdelivr.net:443") || !strings.Contains(prev.DiffText, `"tag": "fragment"`) {
		t.Fatalf("unexpected 3x-ui diff:\n%s", prev.DiffText)
	}
	bakDir := t.TempDir()
	res, err := ad.Apply(ctx, plan, bakDir)
	if err != nil || !res.OK || !res.Restarted || res.BackupPath == "" {
		t.Fatalf("Apply failed: res=%+v err=%v", res, err)
	}
	if !strings.Contains(xrayTpl, `"fragment"`) {
		t.Fatalf("expected fragment outbound persisted in template: %s", xrayTpl)
	}
	ss, _ := inbounds[0]["streamSettings"].(string)
	if !strings.Contains(ss, "cdn.jsdelivr.net:443") || strings.Contains(ss, "dns.google") {
		t.Fatalf("expected blocked SNI replaced in inbound streamSettings: %s", ss)
	}
	rb, err := ad.Rollback(ctx, res.BackupPath)
	if err != nil || !rb.OK || restarted < 2 {
		t.Fatalf("Rollback failed: rb=%+v err=%v restarted=%d", rb, err, restarted)
	}
	origSS, _ := inbounds[0]["streamSettings"].(string)
	if !strings.Contains(origSS, "dns.google:443") {
		t.Fatalf("expected rollback to restore dns.google:443, got: %s", origSS)
	}
}

func TestMarzbanAndMarzneshinAdapters(t *testing.T) {
	var mu sync.Mutex
	coreCfg := map[string]any{
		"inbounds": []any{
			map[string]any{
				"tag":      "VLESS-REALITY",
				"protocol": "vless",
				"port":     443,
				"streamSettings": map[string]any{
					"security": "reality",
					"realitySettings": map[string]any{
						"dest":        "dns.google:443",
						"serverNames": []any{"dns.google"},
					},
				},
			},
		},
		"outbounds": []any{map[string]any{"tag": "direct", "protocol": "freedom"}},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case (r.URL.Path == "/api/admin/token" || r.URL.Path == "/api/admins/token") && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "jwt-ok", "token_type": "bearer"})
		case r.URL.Path == "/api/backends" && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode([]map[string]any{{"name": "xray-main"}})
		case (r.URL.Path == "/api/core/config" || r.URL.Path == "/api/backends/xray-main/config") && r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode(coreCfg)
		case (r.URL.Path == "/api/core/config" || r.URL.Path == "/api/backends/xray-main/config") && r.Method == http.MethodPut:
			var next map[string]any
			_ = json.NewDecoder(r.Body).Decode(&next)
			coreCfg = next
			_ = json.NewEncoder(w).Encode(coreCfg)
		case r.URL.Path == "/api/core/restart" && r.Method == http.MethodPost:
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "restarted"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	plan := PresetTunePlan("irancell-antifrag-2026")
	bakDir := t.TempDir()
	mz := &MarzbanAdapter{PanelKind: "marzban", BaseURL: srv.URL, Username: "admin", Password: "pw"}
	res, err := mz.Apply(context.Background(), plan, bakDir)
	if err != nil || !res.OK || !res.Restarted {
		t.Fatalf("Marzban Apply failed: res=%+v err=%v", res, err)
	}
	b, _ := json.Marshal(coreCfg)
	if !strings.Contains(string(b), `"length":"1-5"`) || !strings.Contains(string(b), "cdn.jsdelivr.net:443") {
		t.Fatalf("expected Marzban config tuned, got %s", string(b))
	}
	if _, err := mz.Rollback(context.Background(), res.BackupPath); err != nil {
		t.Fatalf("Marzban Rollback failed: %v", err)
	}

	mn := &MarzbanAdapter{PanelKind: "marzneshin", BaseURL: srv.URL, Username: "admin", Password: "pw"}
	prev, err := mn.Preview(context.Background(), plan)
	if err != nil || prev.ServerInfo["config_endpoint"] != "/api/backends/xray-main/config" {
		t.Fatalf("Marzneshin Preview failed: prev=%+v err=%v", prev, err)
	}
}

func TestHiddifyAdapterAndSubOptimizerAndVPSScript(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/admin/server_status/":
			if r.Header.Get("Hiddify-API-Key") != "admin-uuid" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
		case "/api/v2/user/all-configs/":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"link": "hy2://pass@example.com:443#udp-fast"},
				{"link": "vless://11111111-1111-1111-1111-111111111111@example.com:443?security=reality&sni=dns.google&type=xhttp#main-xhttp"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	plan := PresetTunePlan("mci-loss-2026")
	plan.FastlyHealthyPOP = "146.75.118.132"
	h := &HiddifyAdapter{BaseURL: srv.URL, APIKey: "admin-uuid"}
	prev, err := h.Preview(context.Background(), plan)
	if err != nil || !prev.Connected || len(prev.UserConfigs) != 2 {
		t.Fatalf("Hiddify Preview failed: prev=%+v err=%v", prev, err)
	}
	if !strings.HasPrefix(prev.UserConfigs[0], "vless://") || !strings.Contains(prev.UserConfigs[0], "cdn.jsdelivr.net") {
		t.Fatalf("expected VLESS xhttp promoted with healthy SNI: %v", prev.UserConfigs)
	}
	if !strings.Contains(prev.ApplyCommands, "tls_fragment_size -v 10-20") {
		t.Fatalf("unexpected Hiddify server commands:\n%s", prev.ApplyCommands)
	}

	rawLinks := "hy2://pass@example.com:443#h\nvless://11111111-1111-1111-1111-111111111111@example.com:443?security=reality&sni=dns.google&type=xhttp#v\n"
	b64Sub := base64.StdEncoding.EncodeToString([]byte(rawLinks))
	bundle, err := OptimizeSubscriptionOrConfig(context.Background(), b64Sub, plan, false)
	if err != nil || bundle.DetectedFormat != "base64-subscription" || bundle.InputCount != 2 {
		t.Fatalf("Base64 optimize failed: bundle=%+v err=%v", bundle, err)
	}
	if !strings.Contains(bundle.HiddifySingBox, "tls_fragment") || !strings.Contains(bundle.XrayClientJSON, "fragment") {
		t.Fatalf("missing client overlay JSON in optimized bundle")
	}

	wgIn := "[Interface]\nPrivateKey = abc=\nAddress = 10.0.0.2/32\n\n[Peer]\nPublicKey = def=\nEndpoint = 1.2.3.4:51820\n"
	wgBundle, err := OptimizeSubscriptionOrConfig(context.Background(), wgIn, plan, false)
	if err != nil || wgBundle.DetectedFormat != "wireguard-conf" || !strings.Contains(wgBundle.OptimizedText, "MTU = 1280") || !strings.Contains(wgBundle.OptimizedText, "PersistentKeepalive = 25") {
		t.Fatalf("WireGuard optimize failed: bundle=%+v err=%v", wgBundle, err)
	}

	script := BuildVPSTuneScript(plan, VPSTuneOptions{ApplySysctl: true, ApplyPanels: true, PinFastlyHost: true, RestartPanels: true})
	lines := strings.Split(script, "\n")
	if len(lines) == 0 || lines[0] != "#!/usr/bin/env bash" {
		t.Fatalf("script missing bash shebang")
	}
	for i := 1; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "#") {
			t.Fatalf("generated VPS script line %d starts with comment marker: %s", i+1, lines[i])
		}
	}
	if !strings.Contains(script, "net.ipv4.tcp_mtu_probing = 0") || strings.Contains(script, "net.ipv4.tcp_mtu_probing = 1") {
		t.Fatalf("expected tcp_mtu_probing = 0 without tcp_mtu_probing = 1 in VPS script")
	}
	if !strings.Contains(script, "/etc/sing-box/config.json") || !strings.Contains(script, "/etc/x-ui/x-ui.db") || !strings.Contains(script, "146.75.118.132") || !strings.Contains(script, "filternet-fastly-pin.invalid") {
		t.Fatalf("generated VPS script missing expected panel/fastly hooks")
	}
	if bashBin, err := exec.LookPath("bash"); err == nil {
		cmd := exec.Command(bashBin, "-n")
		cmd.Stdin = strings.NewReader(script)
		if out, bErr := cmd.CombinedOutput(); bErr != nil {
			t.Fatalf("generated VPS script failed bash -n: %v\n%s", bErr, string(out))
		}
	}
}

func TestGFWQuota2027PresetAndICMPTunnelScriptsAndIPv6Optimize(t *testing.T) {
	qPlan := PresetTunePlan("gfw-tcp-quota-2027")
	if qPlan.EnableMux || !qPlan.PreferIPv6Direct || !qPlan.DisableMTUProbing || qPlan.ClampMTU != 1320 || qPlan.RelayCarrierMode != "icmp-wireguard" {
		t.Fatalf("unexpected gfw-tcp-quota-2027 preset: %+v", qPlan)
	}

	derived := DeriveTunePlan(&filternet.Report{
		ReportID: "FN-QUOTA-2027",
		Summary: filternet.DiagnosisSummary{
			RootCauseVerdict:           "ISP_CORE_FILTERING_CONFIRMED",
			AccessBackboneDegraded:     true,
			PostHandshakeQuotaDetected: true,
			ASNBoundSNIWhitelist:       true,
			ECHOuterSNIBlocked:         true,
		},
	})
	if derived.EnableMux || !derived.PreferIPv6Direct || !derived.DisableMTUProbing || derived.ClampMTU != 1320 || derived.RelayCarrierMode != "icmp-wireguard" {
		t.Fatalf("DeriveTunePlan did not apply quota-2027 bypasses: %+v", derived)
	}
	if !strings.Contains(strings.Join(derived.BlockedRealitySNIs, ","), "cloudflare-ech.com") {
		t.Fatalf("expected cloudflare-ech.com in BlockedRealitySNIs: %v", derived.BlockedRealitySNIs)
	}

	raw := "vless://11111111-1111-1111-1111-111111111111@198.51.100.10:443?security=reality&sni=cloudflare-ech.com&type=xhttp#v4\n" +
		"vless://11111111-1111-1111-1111-111111111111@[2001:db8::1]:443?security=reality&sni=www.microsoft.com&type=xhttp#v6\n"
	bundle, err := OptimizeSubscriptionOrConfig(context.Background(), raw, qPlan, false)
	if err != nil {
		t.Fatalf("OptimizeSubscriptionOrConfig failed: %v", err)
	}
	if !strings.Contains(bundle.OptimizedLinks[0], "2001:db8::1") || !strings.Contains(bundle.OptimizedLinks[0], "ipv6-direct") {
		t.Fatalf("expected IPv6 endpoint promoted first: %v", bundle.OptimizedLinks)
	}
	if !strings.Contains(bundle.OptimizedLinks[0], "mode=packet-up") {
		t.Fatalf("expected xhttp mode=packet-up attached: %s", bundle.OptimizedLinks[0])
	}
	if strings.Contains(bundle.HiddifySingBox, `"multiplex"`) {
		t.Fatalf("sing-box multiplex must stay disabled under quota-2027:\n%s", bundle.HiddifySingBox)
	}
	if !strings.Contains(bundle.XrayClientJSON, `"UseIP"`) {
		t.Fatalf("expected UseIP strategy in xray client overlay:\n%s", bundle.XrayClientJSON)
	}

	icmpBundle, err := BuildICMPTunnelScripts(ICMPTunnelConfig{
		RelayPublicIP: "203.0.113.10",
		ExitPublicIP:  "198.51.100.20",
	})
	if err != nil {
		t.Fatalf("BuildICMPTunnelScripts failed: %v", err)
	}
	if icmpBundle.Config.RelayPrivateKey == "" || icmpBundle.Config.ExitPublicKey == "" || icmpBundle.Config.SharedPassword == "" {
		t.Fatalf("missing generated credentials in ICMP bundle")
	}
	for label, scr := range map[string]string{"exit": icmpBundle.ExitScript, "relay": icmpBundle.RelayScript} {
		lines := strings.Split(scr, "\n")
		if len(lines) == 0 || lines[0] != "#!/usr/bin/env bash" {
			t.Fatalf("%s script missing bash shebang", label)
		}
		for i := 1; i < len(lines); i++ {
			trim := strings.TrimSpace(lines[i])
			if strings.HasPrefix(trim, "#") && trim != "#!/usr/bin/env bash" {
				t.Fatalf("%s script line %d contains comment: %s", label, i+1, lines[i])
			}
		}
		if bashBin, err := exec.LookPath("bash"); err == nil {
			cmd := exec.Command(bashBin, "-n")
			cmd.Stdin = strings.NewReader(scr)
			if out, bErr := cmd.CombinedOutput(); bErr != nil {
				t.Fatalf("%s script failed bash -n: %v\n%s", label, bErr, string(out))
			}
		}
	}
}
