package paneltune

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type OptimizedBundle struct {
	DetectedFormat    string   `json:"detected_format"`
	InputCount        int      `json:"input_count"`
	OptimizedLinks    []string `json:"optimized_links,omitempty"`
	OptimizedText     string   `json:"optimized_text"`
	OptimizedBase64   string   `json:"optimized_base64,omitempty"`
	HiddifySingBox    string   `json:"hiddify_singbox_json,omitempty"`
	XrayClientJSON    string   `json:"xray_client_json,omitempty"`
	Changes           []string `json:"changes"`
}

type scoredLink struct {
	link  string
	score int
	order int
}

func fetchSubURL(ctx context.Context, subURL string, insecureTLS bool) (string, error) {
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureTLS}}
	cli := &http.Client{Transport: tr, Timeout: 20 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, subURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "HiddifyNext/2.5.0")
	resp, err := cli.Do(req)
	if err != nil {
		return "", err
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("subscription HTTP %d", resp.StatusCode)
	}
	return strings.TrimSpace(string(raw)), nil
}

func isProxyLink(line string) bool {
	low := strings.ToLower(strings.TrimSpace(line))
	for _, p := range []string{"vless://", "vmess://", "trojan://", "hy2://", "hysteria2://", "tuic://", "ss://", "wireguard://"} {
		if strings.HasPrefix(low, p) {
			return true
		}
	}
	return false
}

func tryDecodeBase64Sub(s string) (string, bool) {
	compact := strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(s), "\n", ""), "\r", "")
	if compact == "" || strings.Contains(compact, "://") {
		return "", false
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		decoded, err := enc.DecodeString(compact)
		if err == nil && strings.Contains(string(decoded), "://") {
			return string(decoded), true
		}
	}
	return "", false
}

func isBlockedSNI(sni string, plan TunePlan) bool {
	low := strings.ToLower(strings.TrimSpace(sni))
	if low == "" {
		return false
	}
	for _, b := range plan.BlockedRealitySNIs {
		if strings.ToLower(strings.TrimSpace(b)) == low {
			return true
		}
	}
	return false
}

func optimizeShareLink(raw string, plan TunePlan) (string, int, []string) {
	raw = strings.TrimSpace(raw)
	low := strings.ToLower(raw)
	var changes []string
	score := 50

	if strings.HasPrefix(low, "vmess://") {
		b64 := raw[len("vmess://"):]
		var decoded []byte
		var err error
		for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.RawURLEncoding} {
			decoded, err = enc.DecodeString(strings.TrimSpace(b64))
			if err == nil {
				break
			}
		}
		if err != nil {
			return raw, 40, nil
		}
		var obj map[string]any
		if json.Unmarshal(decoded, &obj) != nil {
			return raw, 40, nil
		}
		if netType, _ := obj["net"].(string); strings.EqualFold(netType, "ws") {
			score = 68
		}
		if tlsMode, _ := obj["tls"].(string); strings.EqualFold(tlsMode, "tls") {
			obj["fp"] = "chrome"
			obj["alpn"] = "h2,http/1.1"
			changes = append(changes, "vmess: set fp=chrome & alpn=h2,http/1.1")
		}
		if portVal, ok := obj["port"]; ok {
			ps := fmt.Sprint(portVal)
			if plan.ForcePort443 && ps != "443" {
				score -= 25
				if rem, _ := obj["ps"].(string); !strings.Contains(rem, "[alt-port]") {
					obj["ps"] = strings.TrimSpace(rem + " [alt-port]")
				}
			}
		}
		if addStr, _ := obj["add"].(string); plan.PreferIPv6Direct {
			if ip := net.ParseIP(strings.TrimSpace(addStr)); ip != nil && ip.To4() == nil {
				score += 12
				if rem, _ := obj["ps"].(string); !strings.Contains(rem, "[ipv6-direct]") {
					obj["ps"] = strings.TrimSpace(rem + " [ipv6-direct]")
				}
				changes = append(changes, "promoted native IPv6 endpoint above IPv4 TCP quota")
			}
		}
		outBytes, _ := json.Marshal(obj)
		return "vmess://" + base64.StdEncoding.EncodeToString(outBytes), score, changes
	}

	u, err := url.Parse(raw)
	if err != nil {
		return raw, 20, nil
	}
	scheme := strings.ToLower(u.Scheme)
	q := u.Query()
	port := u.Port()
	if port == "" {
		port = "443"
	}

	switch scheme {
	case "vless":
		sec := strings.ToLower(q.Get("security"))
		netType := strings.ToLower(q.Get("type"))
		if netType == "xhttp" || netType == "splithttp" {
			if plan.PreferXHTTP {
				score = 100
			} else {
				score = 90
			}
		} else if sec == "reality" {
			score = 94
		} else if netType == "ws" {
			score = 72
		} else if netType == "grpc" {
			score = 76
		} else {
			score = 65
		}
		if sec == "reality" {
			curSNI := q.Get("sni")
			if curSNI == "" || isBlockedSNI(curSNI, plan) {
				q.Set("sni", nonEmptyStr(plan.RecommendedRealitySNI, "cloudflare.com"))
				changes = append(changes, fmt.Sprintf("vless: replaced SNI %q -> %q", curSNI, q.Get("sni")))
			}
			if q.Get("fp") == "" {
				q.Set("fp", "chrome")
				changes = append(changes, "vless: set fp=chrome")
			}
		} else if sec == "tls" {
			if q.Get("fp") == "" {
				q.Set("fp", "chrome")
				changes = append(changes, "vless: set fp=chrome")
			}
			if q.Get("alpn") == "" {
				q.Set("alpn", "h2,http/1.1")
				changes = append(changes, "vless: set alpn=h2,http/1.1")
			}
		}
		if plan.FragmentEnabled {
			q.Set("fragment", plan.FragmentRule())
			changes = append(changes, "vless: attached fragment="+plan.FragmentRule())
		}
		if plan.ForcePort443 && port != "443" {
			score -= 30
			if !strings.Contains(u.Fragment, "alt-port") {
				u.Fragment = strings.TrimSpace(u.Fragment + " [alt-port]")
			}
		}
		if (netType == "xhttp" || netType == "splithttp") && (plan.RelayCarrierMode == "icmp-wireguard" || hasFingerprint(plan.DPIFingerprint, "POST_HANDSHAKE_TCP_QUOTA") || hasFingerprint(plan.DPIFingerprint, "FLOW_CUTOFF_EARLY")) && q.Get("mode") == "" {
			q.Set("mode", "packet-up")
			changes = append(changes, "vless: set xhttp mode=packet-up for byte-quota resilience")
		}
		if plan.PreferIPv6Direct {
			if ip := net.ParseIP(u.Hostname()); ip != nil && ip.To4() == nil {
				score += 12
				if !strings.Contains(u.Fragment, "[ipv6-direct]") {
					u.Fragment = strings.TrimSpace(u.Fragment + " [ipv6-direct]")
				}
				changes = append(changes, "promoted native IPv6 endpoint above IPv4 TCP quota")
			}
		}
		u.RawQuery = q.Encode()
		return u.String(), score, changes

	case "trojan":
		score = 78
		if q.Get("fp") == "" {
			q.Set("fp", "chrome")
			changes = append(changes, "trojan: set fp=chrome")
		}
		if q.Get("alpn") == "" {
			q.Set("alpn", "h2,http/1.1")
			changes = append(changes, "trojan: set alpn=h2,http/1.1")
		}
		if plan.FragmentEnabled {
			q.Set("fragment", plan.FragmentRule())
			changes = append(changes, "trojan: attached fragment="+plan.FragmentRule())
		}
		if plan.ForcePort443 && port != "443" {
			score -= 25
		}
		if plan.PreferIPv6Direct {
			if ip := net.ParseIP(u.Hostname()); ip != nil && ip.To4() == nil {
				score += 12
				if !strings.Contains(u.Fragment, "[ipv6-direct]") {
					u.Fragment = strings.TrimSpace(u.Fragment + " [ipv6-direct]")
				}
				changes = append(changes, "promoted native IPv6 endpoint above IPv4 TCP quota")
			}
		}
		u.RawQuery = q.Encode()
		return u.String(), score, changes

	case "hy2", "hysteria2", "tuic", "wireguard":
		score = 60
		if plan.DisableUDPTransports {
			score = 10
			if !strings.Contains(u.Fragment, "udp-blocked") {
				u.Fragment = strings.TrimSpace(u.Fragment + " [udp-blocked]")
			}
			changes = append(changes, fmt.Sprintf("%s: demoted (UDP/QUIC blocked)", scheme))
		}
		return u.String(), score, changes

	case "ss":
		score = 52
		if plan.ForcePort443 && port != "443" {
			score -= 20
		}
		return raw, score, changes
	}
	return raw, score, changes
}

func optimizeWireGuardConf(conf string, plan TunePlan) (string, []string) {
	lines := strings.Split(strings.ReplaceAll(conf, "\r\n", "\n"), "\n")
	var out []string
	var changes []string
	inInterface := false
	inPeer := false
	sawMTU := false
	sawDNS := false
	sawKeepalive := false
	mtuVal := 1280
	if plan.ClampMTU > 0 {
		mtuVal = plan.ClampMTU
	}
	cleanDNS := "1.1.1.1, 9.9.9.9"
	if len(plan.CleanTCP53) > 0 {
		cleanDNS = strings.Join(plan.CleanTCP53, ", ")
	}
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		low := strings.ToLower(trim)
		if strings.HasPrefix(trim, "[") && strings.HasSuffix(trim, "]") {
			if inInterface {
				if !sawMTU {
					out = append(out, fmt.Sprintf("MTU = %d", mtuVal))
					changes = append(changes, fmt.Sprintf("wireguard: added MTU = %d", mtuVal))
				}
				if !sawDNS {
					out = append(out, "DNS = "+cleanDNS)
					changes = append(changes, "wireguard: added DNS = "+cleanDNS)
				}
			}
			if inPeer && !sawKeepalive {
				out = append(out, "PersistentKeepalive = 25")
				changes = append(changes, "wireguard: added PersistentKeepalive = 25")
			}
			inInterface = strings.EqualFold(trim, "[Interface]")
			inPeer = strings.EqualFold(trim, "[Peer]")
			sawMTU = false
			sawDNS = false
			sawKeepalive = false
			out = append(out, line)
			continue
		}
		if inInterface && strings.HasPrefix(low, "mtu") && strings.Contains(trim, "=") {
			sawMTU = true
			out = append(out, fmt.Sprintf("MTU = %d", mtuVal))
			changes = append(changes, fmt.Sprintf("wireguard: set MTU = %d", mtuVal))
			continue
		}
		if inInterface && strings.HasPrefix(low, "dns") && strings.Contains(trim, "=") {
			sawDNS = true
			out = append(out, "DNS = "+cleanDNS)
			changes = append(changes, "wireguard: set DNS = "+cleanDNS)
			continue
		}
		if inPeer && strings.HasPrefix(low, "persistentkeepalive") && strings.Contains(trim, "=") {
			sawKeepalive = true
			out = append(out, "PersistentKeepalive = 25")
			changes = append(changes, "wireguard: set PersistentKeepalive = 25")
			continue
		}
		out = append(out, line)
	}
	if inInterface {
		if !sawMTU {
			out = append(out, fmt.Sprintf("MTU = %d", mtuVal))
			changes = append(changes, fmt.Sprintf("wireguard: added MTU = %d", mtuVal))
		}
		if !sawDNS {
			out = append(out, "DNS = "+cleanDNS)
			changes = append(changes, "wireguard: added DNS = "+cleanDNS)
		}
	}
	if inPeer && !sawKeepalive {
		out = append(out, "PersistentKeepalive = 25")
		changes = append(changes, "wireguard: added PersistentKeepalive = 25")
	}
	return strings.Join(out, "\n"), changes
}

func buildSingBoxOutboundFromLink(raw string, tag string, plan TunePlan) map[string]any {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil
	}
	scheme := strings.ToLower(u.Scheme)
	port, _ := strconv.Atoi(u.Port())
	if port == 0 {
		port = 443
	}
	q := u.Query()
	switch scheme {
	case "vless":
		ob := map[string]any{
			"type":        "vless",
			"tag":         tag,
			"server":      u.Hostname(),
			"server_port": port,
			"uuid":        u.User.Username(),
		}
		if flow := q.Get("flow"); flow != "" {
			ob["flow"] = flow
		}
		sec := strings.ToLower(q.Get("security"))
		if sec == "tls" || sec == "reality" {
			tlsObj := map[string]any{
				"enabled":     true,
				"server_name": nonEmptyStr(q.Get("sni"), plan.RecommendedRealitySNI),
				"utls":        map[string]any{"enabled": true, "fingerprint": nonEmptyStr(q.Get("fp"), "chrome")},
			}
			if sec == "reality" {
				tlsObj["reality"] = map[string]any{
					"enabled":    true,
					"public_key": q.Get("pbk"),
					"short_id":   q.Get("sid"),
				}
			}
			ob["tls"] = tlsObj
		}
		netType := strings.ToLower(q.Get("type"))
		if netType == "ws" {
			ob["transport"] = map[string]any{
				"type":    "ws",
				"path":    nonEmptyStr(q.Get("path"), "/"),
				"headers": map[string]any{"Host": nonEmptyStr(q.Get("host"), u.Hostname())},
			}
		} else if netType == "grpc" {
			ob["transport"] = map[string]any{
				"type":         "grpc",
				"service_name": q.Get("serviceName"),
			}
		}
		if plan.EnableMux {
			conc := plan.MuxConcurrency
			if conc <= 0 {
				conc = 4
			}
			ob["multiplex"] = map[string]any{
				"enabled":         true,
				"protocol":        "h2mux",
				"max_connections": conc,
				"padding":         true,
			}
		}
		return ob
	case "trojan":
		pass := u.User.Username()
		ob := map[string]any{
			"type":        "trojan",
			"tag":         tag,
			"server":      u.Hostname(),
			"server_port": port,
			"password":    pass,
			"tls": map[string]any{
				"enabled":     true,
				"server_name": nonEmptyStr(q.Get("sni"), u.Hostname()),
				"utls":        map[string]any{"enabled": true, "fingerprint": nonEmptyStr(q.Get("fp"), "chrome")},
			},
		}
		return ob
	}
	return nil
}

func buildClientOverlays(links []string, plan TunePlan) (string, string) {
	dnsServers := []any{
		map[string]any{"tag": "filternet-doh", "address": nonEmptyStr(plan.PrimaryDoH, "https://9.9.9.9/dns-query")},
	}
	for i, fb := range plan.FallbackDoH {
		dnsServers = append(dnsServers, map[string]any{"tag": fmt.Sprintf("filternet-doh-fb-%d", i+1), "address": fb})
	}
	directOB := map[string]any{"type": "direct", "tag": "direct"}
	if plan.FragmentEnabled {
		directOB["tls_fragment"] = map[string]any{
			"enabled": true,
			"size":    nonEmptyStr(plan.FragmentLength, "10-20"),
			"sleep":   nonEmptyStr(plan.FragmentInterval, "10-20"),
		}
	}
	outbounds := []any{}
	selectorTags := []string{}
	for i, lnk := range links {
		if i >= 10 {
			break
		}
		tag := fmt.Sprintf("fn-node-%d", i+1)
		if ob := buildSingBoxOutboundFromLink(lnk, tag, plan); ob != nil {
			outbounds = append(outbounds, ob)
			selectorTags = append(selectorTags, tag)
		}
	}
	if len(selectorTags) > 0 {
		sel := map[string]any{
			"type":      "selector",
			"tag":       "proxy",
			"outbounds": selectorTags,
			"default":   selectorTags[0],
		}
		outbounds = append([]any{sel}, outbounds...)
	}
	outbounds = append(outbounds, directOB)
	sbCfg := map[string]any{
		"dns":       map[string]any{"servers": dnsServers},
		"outbounds": outbounds,
	}
	sbJSON, _ := json.MarshalIndent(sbCfg, "", "  ")

	xrayDNS := []any{nonEmptyStr(plan.PrimaryDoH, "https://9.9.9.9/dns-query")}
	for _, fb := range plan.FallbackDoH {
		xrayDNS = append(xrayDNS, fb)
	}
	ds := "UseIPv4"
	if plan.PreferIPv6Direct {
		ds = "UseIP"
	}
	xrayOutbounds := []any{
		map[string]any{"tag": "direct", "protocol": "freedom", "settings": map[string]any{"domainStrategy": ds}},
	}
	if plan.FragmentEnabled {
		xrayOutbounds = append(xrayOutbounds, map[string]any{
			"tag":      "fragment",
			"protocol": "freedom",
			"settings": map[string]any{
				"domainStrategy": ds,
				"fragment": map[string]any{
					"packets":  nonEmptyStr(plan.FragmentPackets, "tlshello"),
					"length":   nonEmptyStr(plan.FragmentLength, "10-20"),
					"interval": nonEmptyStr(plan.FragmentInterval, "10-20"),
				},
			},
		})
	}
	xrayCfg := map[string]any{
		"dns":       map[string]any{"servers": xrayDNS},
		"outbounds": xrayOutbounds,
	}
	xrJSON, _ := json.MarshalIndent(xrayCfg, "", "  ")
	return string(sbJSON), string(xrJSON)
}

func OptimizeSubscriptionOrConfig(ctx context.Context, input string, plan TunePlan, insecureTLS bool) (*OptimizedBundle, error) {
	raw := strings.TrimSpace(input)
	if raw == "" {
		return nil, fmt.Errorf("input config, links, or subscription URL is empty")
	}
	fetched := false
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") {
		if !strings.Contains(raw, "\n") {
			body, err := fetchSubURL(ctx, raw, insecureTLS)
			if err != nil {
				return nil, err
			}
			raw = body
			fetched = true
		}
	}

	if strings.Contains(raw, "[Interface]") && strings.Contains(raw, "[Peer]") {
		tuned, ch := optimizeWireGuardConf(raw, plan)
		return &OptimizedBundle{
			DetectedFormat: "wireguard-conf",
			InputCount:     1,
			OptimizedText:  tuned,
			Changes:        ch,
		}, nil
	}

	if strings.HasPrefix(raw, "{") {
		var cfg map[string]any
		if err := json.Unmarshal([]byte(raw), &cfg); err == nil {
			var ch []string
			format := "xray-json"
			if obs, ok := cfg["outbounds"].([]any); ok && len(obs) > 0 {
				if first, ok := obs[0].(map[string]any); ok {
					if _, hasType := first["type"]; hasType {
						format = "singbox-json"
					}
				}
			}
			if format == "singbox-json" {
				ch = PatchSingBoxConfigMap(cfg, plan)
			} else {
				ch = PatchXrayConfigMap(cfg, plan, plan.ForcePort443)
			}
			outBytes, _ := json.MarshalIndent(cfg, "", "  ")
			return &OptimizedBundle{
				DetectedFormat: format,
				InputCount:     1,
				OptimizedText:  string(outBytes),
				Changes:        ch,
			}, nil
		}
	}

	format := "links"
	if fetched {
		format = "subscription-url"
	}
	if decoded, ok := tryDecodeBase64Sub(raw); ok {
		raw = decoded
		format = "base64-subscription"
	}

	var scored []scoredLink
	var allChanges []string
	seenChange := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		trim := strings.TrimSpace(line)
		if !isProxyLink(trim) {
			continue
		}
		opt, sc, ch := optimizeShareLink(trim, plan)
		scored = append(scored, scoredLink{link: opt, score: sc, order: len(scored)})
		for _, c := range ch {
			if !seenChange[c] {
				seenChange[c] = true
				allChanges = append(allChanges, c)
			}
		}
	}
	if len(scored) == 0 {
		return nil, fmt.Errorf("no supported proxy links, WireGuard config, or Xray/Sing-box JSON detected")
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score != scored[j].score {
			return scored[i].score > scored[j].score
		}
		return scored[i].order < scored[j].order
	})
	links := make([]string, len(scored))
	for i, s := range scored {
		links[i] = s.link
	}
	joined := strings.Join(links, "\n")
	sbOverlay, xrOverlay := buildClientOverlays(links, plan)
	return &OptimizedBundle{
		DetectedFormat:  format,
		InputCount:      len(links),
		OptimizedLinks:  links,
		OptimizedText:   joined,
		OptimizedBase64: base64.StdEncoding.EncodeToString([]byte(joined)),
		HiddifySingBox:  sbOverlay,
		XrayClientJSON:  xrOverlay,
		Changes:         allChanges,
	}, nil
}
