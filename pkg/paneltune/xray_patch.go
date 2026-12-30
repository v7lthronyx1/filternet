package paneltune

import (
	"fmt"
	"strings"
)

func buildServerNameList(plan TunePlan, existing []any) []string {
	blocked := map[string]bool{}
	for _, b := range plan.BlockedRealitySNIs {
		b = strings.ToLower(strings.TrimSpace(b))
		if b != "" {
			blocked[b] = true
		}
	}
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		low := strings.ToLower(s)
		if s == "" || blocked[low] || seen[low] {
			return
		}
		seen[low] = true
		out = append(out, s)
	}
	add(plan.RecommendedRealitySNI)
	for _, h := range plan.HealthyRealitySNIs {
		add(h)
	}
	for _, ex := range existing {
		if str, ok := ex.(string); ok {
			add(str)
		}
	}
	if len(out) == 0 {
		out = []string{nonEmptyStr(plan.RecommendedRealitySNI, "cloudflare.com")}
	}
	return out
}

func patchStreamRealityMap(stream map[string]any, plan TunePlan, label string) []string {
	var changed []string
	if stream == nil {
		return changed
	}
	sec, _ := stream["security"].(string)
	if strings.EqualFold(sec, "reality") {
		rs, ok := stream["realitySettings"].(map[string]any)
		if !ok || rs == nil {
			rs = map[string]any{}
			stream["realitySettings"] = rs
		}
		wantSNI := nonEmptyStr(plan.RecommendedRealitySNI, "cloudflare.com")
		wantDest := wantSNI + ":443"
		if curDest, _ := rs["dest"].(string); curDest != wantDest {
			rs["dest"] = wantDest
			changed = append(changed, fmt.Sprintf("%s: realitySettings.dest %s -> %s", label, curDest, wantDest))
		}
		var exList []any
		if curNames, ok := rs["serverNames"].([]any); ok {
			exList = curNames
		}
		newNames := buildServerNameList(plan, exList)
		rs["serverNames"] = toAnySlice(newNames)
		changed = append(changed, fmt.Sprintf("%s: realitySettings.serverNames = [%s]", label, strings.Join(newNames, ", ")))
	}
	if plan.EnableTCPFastOpen {
		so, ok := stream["sockopt"].(map[string]any)
		if !ok || so == nil {
			so = map[string]any{}
			stream["sockopt"] = so
		}
		if cur, _ := so["tcpFastOpen"].(bool); !cur {
			so["tcpFastOpen"] = true
			changed = append(changed, fmt.Sprintf("%s: sockopt.tcpFastOpen = true", label))
		}
	}
	return changed
}

func toAnySlice(items []string) []any {
	out := make([]any, len(items))
	for i, s := range items {
		out[i] = s
	}
	return out
}

func PatchXrayConfigMap(cfg map[string]any, plan TunePlan, rebindPort443 bool) []string {
	var changed []string
	if cfg == nil {
		return changed
	}
	firstRealityRebound := false
	if inbs, ok := cfg["inbounds"].([]any); ok {
		for idx, raw := range inbs {
			inb, ok := raw.(map[string]any)
			if !ok || inb == nil {
				continue
			}
			tag, _ := inb["tag"].(string)
			if tag == "" {
				tag = fmt.Sprintf("inbound[%d]", idx)
			}
			proto, _ := inb["protocol"].(string)
			if strings.EqualFold(proto, "vless") {
				if stream, ok := inb["streamSettings"].(map[string]any); ok {
					changed = append(changed, patchStreamRealityMap(stream, plan, tag)...)
					if rebindPort443 && plan.ForcePort443 && !firstRealityRebound {
						sec, _ := stream["security"].(string)
						if strings.EqualFold(sec, "reality") {
							if pNum, pOK := numberToInt(inb["port"]); !pOK || pNum != 443 {
								inb["port"] = 443
								changed = append(changed, fmt.Sprintf("%s: port -> 443", tag))
							}
							firstRealityRebound = true
						}
					}
				}
			}
		}
	}

	if plan.FragmentEnabled {
		fragObj := map[string]any{
			"tag":      "fragment",
			"protocol": "freedom",
			"settings": map[string]any{
				"domainStrategy": "UseIPv4",
				"fragment": map[string]any{
					"packets":  nonEmptyStr(plan.FragmentPackets, "tlshello"),
					"length":   nonEmptyStr(plan.FragmentLength, "10-20"),
					"interval": nonEmptyStr(plan.FragmentInterval, "10-20"),
				},
			},
		}
		var outbounds []any
		if cur, ok := cfg["outbounds"].([]any); ok {
			outbounds = cur
		}
		replaced := false
		for i, raw := range outbounds {
			ob, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if tag, _ := ob["tag"].(string); tag == "fragment" {
				outbounds[i] = fragObj
				replaced = true
				break
			}
		}
		if !replaced {
			outbounds = append(outbounds, fragObj)
		}
		cfg["outbounds"] = outbounds
		changed = append(changed, fmt.Sprintf("outbounds.fragment = %s", plan.FragmentRule()))
	}

	if plan.PrimaryDoH != "" || len(plan.CleanTCP53) > 0 {
		dnsObj, ok := cfg["dns"].(map[string]any)
		if !ok || dnsObj == nil {
			dnsObj = map[string]any{}
			cfg["dns"] = dnsObj
		}
		var servers []any
		seenDNS := map[string]bool{}
		addDNS := func(val any) {
			if s, ok := val.(string); ok {
				if seenDNS[s] {
					return
				}
				seenDNS[s] = true
			}
			servers = append(servers, val)
		}
		if plan.PrimaryDoH != "" {
			addDNS(plan.PrimaryDoH)
		}
		for _, fb := range plan.FallbackDoH {
			if strings.TrimSpace(fb) != "" {
				addDNS(strings.TrimSpace(fb))
			}
		}
		for _, t := range plan.CleanTCP53 {
			t = strings.TrimSpace(t)
			if t != "" {
				addDNS("tcp://" + t)
			}
		}
		if curServers, ok := dnsObj["servers"].([]any); ok {
			for _, cs := range curServers {
				switch v := cs.(type) {
				case string:
					if strings.EqualFold(v, "localhost") {
						addDNS(v)
					}
				case map[string]any:
					servers = append(servers, v)
				}
			}
		}
		dnsObj["servers"] = servers
		changed = append(changed, fmt.Sprintf("dns.servers updated (%d entries)", len(servers)))
	}
	return changed
}

func PatchSingBoxConfigMap(cfg map[string]any, plan TunePlan) []string {
	var changed []string
	if cfg == nil {
		return changed
	}
	wantSNI := nonEmptyStr(plan.RecommendedRealitySNI, "cloudflare.com")
	if inbs, ok := cfg["inbounds"].([]any); ok {
		for idx, raw := range inbs {
			inb, ok := raw.(map[string]any)
			if !ok || inb == nil {
				continue
			}
			tag, _ := inb["tag"].(string)
			if tag == "" {
				tag = fmt.Sprintf("inbound[%d]", idx)
			}
			if tlsObj, ok := inb["tls"].(map[string]any); ok {
				if realObj, ok := tlsObj["reality"].(map[string]any); ok {
					enabled, _ := realObj["enabled"].(bool)
					if enabled {
						tlsObj["server_name"] = wantSNI
						hs, ok := realObj["handshake"].(map[string]any)
						if !ok || hs == nil {
							hs = map[string]any{}
							realObj["handshake"] = hs
						}
						hs["server"] = wantSNI
						hs["server_port"] = 443
						changed = append(changed, fmt.Sprintf("%s: reality handshake -> %s:443", tag, wantSNI))
					}
				}
			}
		}
	}

	if obs, ok := cfg["outbounds"].([]any); ok {
		for idx, raw := range obs {
			ob, ok := raw.(map[string]any)
			if !ok || ob == nil {
				continue
			}
			tag, _ := ob["tag"].(string)
			if tag == "" {
				tag = fmt.Sprintf("outbound[%d]", idx)
			}
			typ, _ := ob["type"].(string)
			if typ == "direct" && plan.FragmentEnabled {
				ob["tls_fragment"] = map[string]any{
					"enabled": true,
					"size":    nonEmptyStr(plan.FragmentLength, "10-20"),
					"sleep":   nonEmptyStr(plan.FragmentInterval, "10-20"),
				}
				changed = append(changed, fmt.Sprintf("%s: tls_fragment enabled (%s)", tag, plan.FragmentRule()))
			}
			if (typ == "vless" || typ == "trojan" || typ == "vmess") && plan.EnableMux {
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
				changed = append(changed, fmt.Sprintf("%s: multiplex h2mux (%d)", tag, conc))
			}
		}
	}

	if plan.PrimaryDoH != "" {
		dnsObj, ok := cfg["dns"].(map[string]any)
		if !ok || dnsObj == nil {
			dnsObj = map[string]any{}
			cfg["dns"] = dnsObj
		}
		var servers []any
		servers = append(servers, map[string]any{
			"tag":     "filternet-doh-primary",
			"address": plan.PrimaryDoH,
		})
		for i, fb := range plan.FallbackDoH {
			if strings.TrimSpace(fb) != "" {
				servers = append(servers, map[string]any{
					"tag":     fmt.Sprintf("filternet-doh-fb-%d", i+1),
					"address": strings.TrimSpace(fb),
				})
			}
		}
		dnsObj["servers"] = servers
		changed = append(changed, fmt.Sprintf("dns.servers -> %s (+%d fallback)", plan.PrimaryDoH, len(servers)-1))
	}
	return changed
}

func numberToInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	default:
		return 0, false
	}
}
