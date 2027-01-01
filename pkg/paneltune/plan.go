package paneltune

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

type TunePlan struct {
	SourceReportID        string   `json:"source_report_id"`
	SourceVerdict         string   `json:"source_verdict"`
	HealthScore           int      `json:"health_score"`
	DPIProfile            string   `json:"dpi_profile"`
	DPIFingerprint        []string `json:"dpi_fingerprint,omitempty"`
	PresetName            string   `json:"preset_name,omitempty"`
	RecommendedRealitySNI string   `json:"recommended_reality_sni"`
	HealthyRealitySNIs    []string `json:"healthy_reality_snis,omitempty"`
	BlockedRealitySNIs    []string `json:"blocked_reality_snis,omitempty"`
	FragmentEnabled       bool     `json:"fragment_enabled"`
	FragmentPackets       string   `json:"fragment_packets"`
	FragmentLength        string   `json:"fragment_length"`
	FragmentInterval      string   `json:"fragment_interval"`
	FragmentReasonEN      string   `json:"fragment_reason_en,omitempty"`
	FragmentReasonFA      string   `json:"fragment_reason_fa,omitempty"`
	EnableMux             bool     `json:"enable_mux"`
	MuxConcurrency        int      `json:"mux_concurrency"`
	PreferXHTTP           bool     `json:"prefer_xhttp"`
	PreferIPv6Direct      bool     `json:"prefer_ipv6_direct,omitempty"`
	DisableMTUProbing     bool     `json:"disable_mtu_probing,omitempty"`
	RelayCarrierMode      string   `json:"relay_carrier_mode,omitempty"`
	DisableUDPTransports  bool     `json:"disable_udp_transports"`
	ForcePort443          bool     `json:"force_port_443"`
	ClampMTU              int      `json:"clamp_mtu"`
	PrimaryDoH            string   `json:"primary_doh"`
	FallbackDoH           []string `json:"fallback_doh,omitempty"`
	CleanTCP53            []string `json:"clean_tcp53,omitempty"`
	EnableBBR             bool     `json:"enable_bbr"`
	EnableTCPFastOpen     bool     `json:"enable_tcp_fast_open"`
	FastlyHealthyPOP      string   `json:"fastly_healthy_pop,omitempty"`
	ActionsEN             []string `json:"actions_en,omitempty"`
	ActionsFA             []string `json:"actions_fa,omitempty"`
}

type PanelPreview struct {
	PanelType      string         `json:"panel_type"`
	TargetURL      string         `json:"target_url"`
	Connected      bool           `json:"connected"`
	ServerInfo     map[string]any `json:"server_info,omitempty"`
	BeforeJSON     string         `json:"before_json,omitempty"`
	AfterJSON      string         `json:"after_json,omitempty"`
	DiffText       string         `json:"diff_text,omitempty"`
	SummaryChanges []string       `json:"summary_changes,omitempty"`
	ApplyCommands  string         `json:"apply_commands,omitempty"`
	UserConfigs    []string       `json:"user_configs,omitempty"`
	Snapshot       any            `json:"-"`
}

type PanelApplyResult struct {
	OK             bool     `json:"ok"`
	PanelType      string   `json:"panel_type"`
	TargetURL      string   `json:"target_url"`
	BackupPath     string   `json:"backup_path,omitempty"`
	Restarted      bool     `json:"restarted"`
	SummaryChanges []string `json:"summary_changes,omitempty"`
	Message        string   `json:"message"`
}

type BackupRecord struct {
	ID         string          `json:"id"`
	CreatedUTC string          `json:"created_utc"`
	PanelType  string          `json:"panel_type"`
	TargetURL  string          `json:"target_url"`
	Payload    json.RawMessage `json:"payload"`
}

type BackupMeta struct {
	ID         string `json:"id"`
	Path       string `json:"path"`
	CreatedUTC string `json:"created_utc"`
	PanelType  string `json:"panel_type"`
	TargetURL  string `json:"target_url"`
}

type PresetInfo struct {
	Name    string `json:"name"`
	LabelEN string `json:"label_en"`
	LabelFA string `json:"label_fa"`
}

func AvailablePresets() []PresetInfo {
	return []PresetInfo{
		{
			Name:    "gfw-tcp-quota-2027",
			LabelEN: "Iran GFW Post-Handshake ~1.2KB TCP Quota & SNI Whitelist (Jan 2027)",
			LabelFA: "فیلترینگ سقف ۱.۲ کیلوبایت TCP، وایت‌لیست SNI و بایپس IPv6 / ICMP+WG (۲۰۲۷)",
		},
		{
			Name:    "mci-loss-2026",
			LabelEN: "MCI High-Loss & Record-Split (Dec 2026)",
			LabelFA: "همراه اول — افت شدید هاپ ۳ و Record Split",
		},
		{
			Name:    "irancell-antifrag-2026",
			LabelEN: "Irancell Anti-Fragment RST Trap (Dec 2026)",
			LabelFA: "ایرانسل — تله ضدفرگمنت و برش ریز زیر ۵ بایت",
		},
		{
			Name:    "tci-http302-2026",
			LabelEN: "TCI Inline HTTP 302 & Alt-Port Block",
			LabelFA: "مخابرات — تزریق HTTP 302 و مسدودیت پورت‌های جایگزین",
		},
	}
}

func PresetTunePlan(name string) TunePlan {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "gfw-tcp-quota-2027":
		p := TunePlan{
			SourceReportID:        "PRESET-GFW-QUOTA-2027",
			SourceVerdict:         "ISP_CORE_FILTERING_CONFIRMED",
			HealthScore:           6,
			DPIProfile:            "POST_HANDSHAKE_QUOTA_WHITELIST",
			DPIFingerprint:        []string{"POST_HANDSHAKE_TCP_QUOTA", "ASN_BOUND_SNI_WHITELIST", "CLOUDFLARE_ECH_BLOCKED", "QUIC_UDP_BLACKHOLE"},
			PresetName:            "gfw-tcp-quota-2027",
			RecommendedRealitySNI: "www.microsoft.com",
			HealthyRealitySNIs:    []string{"www.microsoft.com", "speed.cloudflare.com", "cdnjs.cloudflare.com"},
			BlockedRealitySNIs:    []string{"dns.google", "cloudflare-ech.com", "workers.dev", "pages.dev"},
			FragmentEnabled:       false,
			FragmentPackets:       "tlshello",
			FragmentLength:        "10-20",
			FragmentInterval:      "10-20",
			FragmentReasonEN:      "Post-handshake ~1.2 KB byte-quota counts cumulative TCP stream bytes regardless of ClientHello splitting; use IPv6 + XHTTP packet-up + Mux=OFF or ICMP+WireGuard relay transit.",
			FragmentReasonFA:      "سقف ~۱.۲ کیلوبایت بایت‌های تجمعی TCP را می‌شمارد و فرگمنت ClientHello اثری ندارد؛ از IPv6 + XHTTP packet-up + Mux=OFF یا پل ICMP+WireGuard استفاده کنید.",
			EnableMux:             false,
			MuxConcurrency:        4,
			PreferXHTTP:           true,
			PreferIPv6Direct:      true,
			DisableMTUProbing:     true,
			RelayCarrierMode:      "icmp-wireguard",
			DisableUDPTransports:  true,
			ForcePort443:          true,
			ClampMTU:              1320,
			PrimaryDoH:            "https://8.8.8.8/dns-query",
			FallbackDoH:           []string{"https://9.9.9.9/dns-query", "https://1.1.1.1/dns-query"},
			CleanTCP53:            []string{"8.8.8.8", "1.1.1.1"},
			EnableBBR:             true,
			EnableTCPFastOpen:     true,
		}
		populatePlanActions(&p)
		return p
	case "irancell-antifrag-2026":
		p := TunePlan{
			SourceReportID:        "PRESET-IRANCELL-2026",
			SourceVerdict:         "ISP_CORE_FILTERING_CONFIRMED",
			HealthScore:           18,
			DPIProfile:            "ANTI_FRAG_RST_GUARD",
			DPIFingerprint:        []string{"ANTI_FRAG_RST_TRAP_ON_CDN", "QUIC_UDP_BLACKHOLE", "SNI_RESET_INJECTION"},
			PresetName:            "irancell-antifrag-2026",
			RecommendedRealitySNI: "cdn.jsdelivr.net",
			HealthyRealitySNIs:    []string{"cdn.jsdelivr.net", "microsoft.com", "cloudflare.com"},
			BlockedRealitySNIs:    []string{"dns.google"},
			FragmentEnabled:       true,
			FragmentPackets:       "tlshello",
			FragmentLength:        "1-5",
			FragmentInterval:      "5-15",
			FragmentReasonEN:      "Anti-fragmentation RST trap detected on CDN: sub-5B TLS header micro-split bypasses resets.",
			FragmentReasonFA:      "تله ضدفرگمنت روی CDN: برش ریز زیر ۵ بایت (tlshello,1-5,5-15) ریست جعلی را دور می‌زند.",
			EnableMux:             false,
			MuxConcurrency:        4,
			PreferXHTTP:           true,
			DisableUDPTransports:  true,
			ForcePort443:          true,
			ClampMTU:              1280,
			PrimaryDoH:            "https://9.9.9.9/dns-query",
			FallbackDoH:           []string{"https://8.8.8.8/dns-query", "https://94.140.14.14/dns-query"},
			CleanTCP53:            []string{"1.1.1.1", "8.8.8.8", "9.9.9.9"},
			EnableBBR:             true,
			EnableTCPFastOpen:     true,
		}
		populatePlanActions(&p)
		return p
	case "tci-http302-2026":
		p := TunePlan{
			SourceReportID:        "PRESET-TCI-2026",
			SourceVerdict:         "ISP_CORE_FILTERING_CONFIRMED",
			HealthScore:           16,
			DPIProfile:            "INLINE_HTTP302_PROXY",
			DPIFingerprint:        []string{"INLINE_HTTP302_ON_443", "QUIC_UDP_BLACKHOLE", "CASE_SENSITIVE_SNI_DPI"},
			PresetName:            "tci-http302-2026",
			RecommendedRealitySNI: "microsoft.com",
			HealthyRealitySNIs:    []string{"microsoft.com", "cdn.jsdelivr.net", "cloudflare.com"},
			BlockedRealitySNIs:    []string{"dns.google"},
			FragmentEnabled:       true,
			FragmentPackets:       "tlshello",
			FragmentLength:        "10-30",
			FragmentInterval:      "1-5",
			FragmentReasonEN:      "Inline HTTP 302 middlebox on port 443: TLS record splitting bypasses SNI matching.",
			FragmentReasonFA:      "تزریق HTTP 302 روی پورت ۴۴۳: فرگمنت TLS Record از تطبیق SNI عبور می‌کند.",
			EnableMux:             true,
			MuxConcurrency:        4,
			PreferXHTTP:           true,
			DisableUDPTransports:  true,
			ForcePort443:          true,
			ClampMTU:              1280,
			PrimaryDoH:            "https://9.9.9.9/dns-query",
			FallbackDoH:           []string{"https://94.140.14.14/dns-query", "https://8.8.8.8/dns-query"},
			CleanTCP53:            []string{"9.9.9.9", "1.1.1.1"},
			EnableBBR:             true,
			EnableTCPFastOpen:     true,
		}
		populatePlanActions(&p)
		return p
	default:
		p := TunePlan{
			SourceReportID:        "PRESET-MCI-2026",
			SourceVerdict:         "ISP_CORE_FILTERING_CONFIRMED",
			HealthScore:           8,
			DPIProfile:            "MID_PATH_RST_INJECTOR",
			DPIFingerprint:        []string{"SNI_RESET_INJECTION", "QUIC_UDP_BLACKHOLE", "ISP_ACCESS_HOP_LOSS_DEGRADATION", "INTL_UPLOAD_STALL_CHOKE", "TCP_SPLIT_2B_BLOCKED_REC_REQUIRED"},
			PresetName:            "mci-loss-2026",
			RecommendedRealitySNI: "cdn.jsdelivr.net",
			HealthyRealitySNIs:    []string{"cdn.jsdelivr.net", "microsoft.com", "cloudflare.com"},
			BlockedRealitySNIs:    []string{"dns.google"},
			FragmentEnabled:       true,
			FragmentPackets:       "tlshello",
			FragmentLength:        "10-20",
			FragmentInterval:      "10-20",
			FragmentReasonEN:      "split_2b triggers RSTs under high Hop-3 loss; compact TLS record split (10-20,10-20) stays stable.",
			FragmentReasonFA:      "تکه‌بندی ۲بایتی split_2b روی خط پُرافت RST می‌خورد؛ TLS Record Split فشرده (10-20,10-20) پایدارتر است.",
			EnableMux:             true,
			MuxConcurrency:        4,
			PreferXHTTP:           true,
			DisableUDPTransports:  true,
			ForcePort443:          false,
			ClampMTU:              1280,
			PrimaryDoH:            "https://9.9.9.9/dns-query",
			FallbackDoH:           []string{"https://8.8.8.8/dns-query", "https://94.140.14.14/dns-query"},
			CleanTCP53:            []string{"9.9.9.9", "8.8.8.8", "1.1.1.1"},
			EnableBBR:             true,
			EnableTCPFastOpen:     true,
		}
		populatePlanActions(&p)
		return p
	}
}

func hasFingerprint(tags []string, want string) bool {
	for _, t := range tags {
		if t == want {
			return true
		}
	}
	return false
}

func parseFragRule(rule string) (string, string, string) {
	parts := strings.Split(strings.TrimSpace(rule), ",")
	packets := "tlshello"
	length := "10-30"
	interval := "1-5"
	if len(parts) >= 1 && parts[0] != "" && parts[0] != "none" {
		packets = strings.TrimSpace(parts[0])
	}
	if len(parts) >= 2 && parts[1] != "" {
		length = strings.TrimSpace(parts[1])
	}
	if len(parts) >= 3 && parts[2] != "" {
		interval = strings.TrimSpace(parts[2])
	}
	return packets, length, interval
}

func DeriveTunePlan(rep *filternet.Report) TunePlan {
	if rep == nil {
		return PresetTunePlan("mci-loss-2026")
	}
	s := rep.Summary
	plan := TunePlan{
		SourceReportID:        rep.ReportID,
		SourceVerdict:         s.RootCauseVerdict,
		HealthScore:           s.HealthScore,
		DPIProfile:            s.DPIProfile,
		DPIFingerprint:        append([]string(nil), s.DPIFingerprint...),
		RecommendedRealitySNI: strings.TrimSpace(s.RecommendedRealitySNI),
		FragmentPackets:       "tlshello",
		FragmentLength:        "10-30",
		FragmentInterval:      "1-5",
		MuxConcurrency:        4,
		EnableBBR:             true,
		EnableTCPFastOpen:     true,
	}

	seenHealthy := map[string]bool{}
	for _, r := range rep.Protocols.RealitySNIs {
		if r.SNI == "" {
			continue
		}
		if r.OK && r.TLS13 {
			if !seenHealthy[r.SNI] {
				seenHealthy[r.SNI] = true
				plan.HealthyRealitySNIs = append(plan.HealthyRealitySNIs, r.SNI)
			}
			if plan.RecommendedRealitySNI == "" && r.H2 {
				plan.RecommendedRealitySNI = r.SNI
			}
		} else {
			plan.BlockedRealitySNIs = append(plan.BlockedRealitySNIs, r.SNI)
		}
	}
	if plan.RecommendedRealitySNI == "" {
		if len(plan.HealthyRealitySNIs) > 0 {
			plan.RecommendedRealitySNI = plan.HealthyRealitySNIs[0]
		} else {
			plan.RecommendedRealitySNI = "cloudflare.com"
		}
	}
	if len(plan.HealthyRealitySNIs) == 0 {
		plan.HealthyRealitySNIs = []string{plan.RecommendedRealitySNI, "cdn.jsdelivr.net", "microsoft.com"}
	} else if !seenHealthy[plan.RecommendedRealitySNI] {
		plan.HealthyRealitySNIs = append([]string{plan.RecommendedRealitySNI}, plan.HealthyRealitySNIs...)
	}

	switch {
	case s.AntiFragTrapDetected:
		plan.FragmentEnabled = true
		plan.FragmentPackets = "tlshello"
		plan.FragmentLength = "1-5"
		plan.FragmentInterval = "5-15"
		plan.FragmentReasonEN = "Anti-fragmentation RST trap detected on CDN; sub-5B TLS header split avoids middlebox resets."
		plan.FragmentReasonFA = "تله ضدفرگمنت روی CDN شناسایی شد؛ برش ریز زیر ۵ بایت (tlshello,1-5,5-15) ریست را دور می‌زند."
	case hasFingerprint(s.DPIFingerprint, "TCP_SPLIT_2B_BLOCKED_REC_REQUIRED") || (s.AccessBackboneDegraded && s.SNIResetConfirmed):
		plan.FragmentEnabled = true
		plan.FragmentPackets = "tlshello"
		plan.FragmentLength = "10-20"
		plan.FragmentInterval = "10-20"
		plan.FragmentReasonEN = "High access-hop loss and split_2b resets detected; compact TLS record split (10-20,10-20) prevents RSTs and timeouts."
		plan.FragmentReasonFA = "افت شدید هاپ دسترسی و ریست‌شدن split_2b شناسایی شد؛ فرگمنت TLS Record فشرده (10-20,10-20) پایدارتر است."
	case s.SNIResetConfirmed || s.InlineHTTP302Injected:
		plan.FragmentEnabled = true
		if s.RecommendedFragment != "" && s.RecommendedFragment != "none" {
			plan.FragmentPackets, plan.FragmentLength, plan.FragmentInterval = parseFragRule(s.RecommendedFragment)
		} else {
			plan.FragmentPackets, plan.FragmentLength, plan.FragmentInterval = "tlshello", "10-30", "1-5"
		}
		plan.FragmentReasonEN = "Active SNI/HTTP-302 DPI injection detected; TLS ClientHello fragmentation is required."
		plan.FragmentReasonFA = "تزریق فعال SNI/HTTP-302 تایید شد؛ فرگمنت ClientHello برای عبور لازم است."
	default:
		plan.FragmentEnabled = false
		plan.FragmentReasonEN = "No active SNI reset or inline HTTP-302 DPI detected; fragmentation stays off by default."
		plan.FragmentReasonFA = "تزریق فعال DPI شناسایی نشد؛ فرگمنت به‌صورت پیش‌فرض خاموش می‌ماند."
	}

	plan.EnableMux = s.AccessBackboneDegraded || s.UploadStallDetected || (s.IntlSingleStreamRatio > 0 && s.IntlSingleStreamRatio < 0.70)
	plan.PreferXHTTP = s.AccessBackboneDegraded || s.UploadStallDetected || s.AntiFragTrapDetected
	if s.PostHandshakeQuotaDetected || len(s.FlowCutoffProviders) > 0 {
		plan.EnableMux = false
		plan.PreferXHTTP = true
		plan.PreferIPv6Direct = true
		plan.DisableMTUProbing = true
		if s.PostHandshakeQuotaDetected {
			plan.ClampMTU = 1320
			plan.RelayCarrierMode = "icmp-wireguard"
		}
	}
	if s.ECHOuterSNIBlocked || s.ASNBoundSNIWhitelist {
		seenBlocked := map[string]bool{}
		for _, b := range plan.BlockedRealitySNIs {
			seenBlocked[strings.ToLower(strings.TrimSpace(b))] = true
		}
		for _, bad := range []string{"cloudflare-ech.com", "workers.dev", "pages.dev"} {
			if !seenBlocked[bad] {
				plan.BlockedRealitySNIs = append(plan.BlockedRealitySNIs, bad)
				seenBlocked[bad] = true
			}
		}
	}
	plan.DisableUDPTransports = s.QUICBlocked
	plan.ForcePort443 = s.AltPortsBlocked
	if plan.ClampMTU == 0 && (s.UDPLargePacketDrop || s.UploadStallDetected) {
		plan.ClampMTU = 1280
	}

	for _, u := range s.WorkingBareIPDoH {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		if plan.PrimaryDoH == "" {
			plan.PrimaryDoH = u
		} else {
			plan.FallbackDoH = append(plan.FallbackDoH, u)
		}
	}
	if plan.PrimaryDoH == "" && strings.HasPrefix(s.RecommendedDNS, "https://") {
		plan.PrimaryDoH = s.RecommendedDNS
	}
	if plan.PrimaryDoH == "" {
		plan.PrimaryDoH = "https://9.9.9.9/dns-query"
		plan.FallbackDoH = []string{"https://8.8.8.8/dns-query", "https://94.140.14.14/dns-query"}
	}
	plan.CleanTCP53 = append([]string(nil), s.CleanTCP53Servers...)
	if s.FastlyStalledCount > 0 && s.FastlyHealthyPOP != "" {
		plan.FastlyHealthyPOP = s.FastlyHealthyPOP
	}

	populatePlanActions(&plan)
	return plan
}

func populatePlanActions(p *TunePlan) {
	p.ActionsEN = nil
	p.ActionsFA = nil
	p.ActionsEN = append(p.ActionsEN, fmt.Sprintf("Set Reality SNI/dest to %s (pool: %s)", p.RecommendedRealitySNI, strings.Join(p.HealthyRealitySNIs, ", ")))
	p.ActionsFA = append(p.ActionsFA, fmt.Sprintf("تنظیم SNI و dest ریالیتی روی %s (استخر سالم: %s)", p.RecommendedRealitySNI, strings.Join(p.HealthyRealitySNIs, ", ")))
	if p.FragmentEnabled {
		rule := fmt.Sprintf("%s,%s,%s", p.FragmentPackets, p.FragmentLength, p.FragmentInterval)
		p.ActionsEN = append(p.ActionsEN, fmt.Sprintf("Enable TLS fragment (%s) on freedom outbound", rule))
		p.ActionsFA = append(p.ActionsFA, fmt.Sprintf("فعال‌سازی فرگمنت TLS (%s) روی خروجی freedom", rule))
	} else {
		p.ActionsEN = append(p.ActionsEN, "Keep TLS fragment disabled (clean path)")
		p.ActionsFA = append(p.ActionsFA, "غیرفعال نگه‌داشتن فرگمنت TLS (مسیر سالم)")
	}
	if p.EnableMux {
		p.ActionsEN = append(p.ActionsEN, fmt.Sprintf("Enable loss-resilient Mux (h2mux, concurrency %d) for loss/single-stream choke", p.MuxConcurrency))
		p.ActionsFA = append(p.ActionsFA, fmt.Sprintf("فعال‌سازی Mux مقاوم در برابر افت پکت (h2mux با ظرفیت %d)", p.MuxConcurrency))
	}
	if p.PreferXHTTP {
		p.ActionsEN = append(p.ActionsEN, "Prioritize VLESS Reality XHTTP / Vision over legacy transports")
		p.ActionsFA = append(p.ActionsFA, "اولویت‌دهی VLESS Reality XHTTP / Vision در ابتدای سابسکریپشن")
	}
	if p.DisableUDPTransports {
		p.ActionsEN = append(p.ActionsEN, "Demote UDP/QUIC protocols (Hysteria2, TUIC, WireGuard) behind TCP/443")
		p.ActionsFA = append(p.ActionsFA, "انتقال پروتکل‌های UDP/QUIC (Hysteria2، TUIC، WireGuard) به انتهای لیست")
	}
	if p.ForcePort443 {
		p.ActionsEN = append(p.ActionsEN, "Prefer port 443 (alternate ports blocked on active ISP)")
		p.ActionsFA = append(p.ActionsFA, "هدایت به پورت ۴۴۳ (پورت‌های جایگزین مسدود شده‌اند)")
	}
	if p.PrimaryDoH != "" {
		p.ActionsEN = append(p.ActionsEN, fmt.Sprintf("Configure bare-IP DoH %s with fallbacks", p.PrimaryDoH))
		p.ActionsFA = append(p.ActionsFA, fmt.Sprintf("تنظیم DoH آی‌پی خالص روی %s همراه با سرورهای پشتیبان", p.PrimaryDoH))
	}
	if p.ClampMTU > 0 {
		p.ActionsEN = append(p.ActionsEN, fmt.Sprintf("Clamp WireGuard MTU to %d and keepalive to 25s", p.ClampMTU))
		p.ActionsFA = append(p.ActionsFA, fmt.Sprintf("تنظیم MTU وایرگارد روی %d و Keepalive روی 25 ثانیه", p.ClampMTU))
	}
	if p.PreferIPv6Direct {
		p.ActionsEN = append(p.ActionsEN, "Promote native dual-stack IPv6 endpoints and enable IPv6 listener (::) when available")
		p.ActionsFA = append(p.ActionsFA, "اولویت‌دهی لینک‌های بومی IPv6 و فعال‌سازی شنود دوپشته (::) در سرور")
	}
	if p.DisableMTUProbing {
		p.ActionsEN = append(p.ActionsEN, "Disable Linux PLPMTUD (net.ipv4.tcp_mtu_probing=0, tcp_base_mss=1024) to prevent MSS=48B collapse")
		p.ActionsFA = append(p.ActionsFA, "غیرفعال‌سازی tcp_mtu_probing لینوکس (مقدار 0 و tcp_base_mss=1024) برای جلوگیری از سقوط MSS به ۴۸ بایت")
	}
	if p.RelayCarrierMode == "icmp-wireguard" {
		p.ActionsEN = append(p.ActionsEN, "Use WireGuard (MTU 1320) over udp2raw ICMP carrier for relay-to-exit transit")
		p.ActionsFA = append(p.ActionsFA, "استفاده از تانل WireGuard (MTU 1320) روی حامل ICMP (udp2raw) برای پل ریلی")
	}
	if p.EnableBBR {
		p.ActionsEN = append(p.ActionsEN, "Enable Linux TCP BBR + fq qdisc + TCP Fast Open")
		p.ActionsFA = append(p.ActionsFA, "فعال‌سازی الگوریتم BBR، fq و TCP Fast Open در هسته لینوکس سرور")
	}
}

func (p TunePlan) FragmentRule() string {
	if !p.FragmentEnabled {
		return "none"
	}
	return fmt.Sprintf("%s,%s,%s", nonEmptyStr(p.FragmentPackets, "tlshello"), nonEmptyStr(p.FragmentLength, "10-30"), nonEmptyStr(p.FragmentInterval, "1-5"))
}

func nonEmptyStr(v, fallback string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return fallback
	}
	return v
}

func DefaultBackupDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(os.TempDir(), "filternet-backups")
	}
	return filepath.Join(home, ".config", "filternet", "backups")
}

func SaveBackup(dir, panelType, targetURL string, payload any) (string, error) {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultBackupDir()
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	rnd := make([]byte, 4)
	_, _ = rand.Read(rnd)
	now := time.Now().UTC()
	id := fmt.Sprintf("%s-%s-%s", sanitizeToken(panelType), now.Format("20060102-150405"), hex.EncodeToString(rnd))
	rec := BackupRecord{
		ID:         id,
		CreatedUTC: now.Format(time.RFC3339),
		PanelType:  panelType,
		TargetURL:  targetURL,
		Payload:    rawPayload,
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, id+".json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func ListBackups(dir string) ([]BackupMeta, error) {
	if strings.TrimSpace(dir) == "" {
		dir = DefaultBackupDir()
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []BackupMeta
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		rec, rErr := LoadBackup(p)
		if rErr != nil {
			continue
		}
		out = append(out, BackupMeta{
			ID:         rec.ID,
			Path:       p,
			CreatedUTC: rec.CreatedUTC,
			PanelType:  rec.PanelType,
			TargetURL:  rec.TargetURL,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedUTC > out[j].CreatedUTC
	})
	return out, nil
}

func LoadBackup(path string) (*BackupRecord, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rec BackupRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func sanitizeToken(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteByte(c)
		}
	}
	if b.Len() == 0 {
		return "panel"
	}
	return b.String()
}

func UnifiedTextDiff(label, before, after string) string {
	if before == after {
		return fmt.Sprintf("--- %s (before)\n+++ %s (after)\n(no changes)\n", label, label)
	}
	const context = 2
	ops := diffLines(strings.Split(before, "\n"), strings.Split(after, "\n"))
	var out strings.Builder
	fmt.Fprintf(&out, "--- %s (before)\n+++ %s (after)\n", label, label)

	lineA, lineB := 1, 1
	advance := func(op diffOp) {
		if op.kind != '+' {
			lineA++
		}
		if op.kind != '-' {
			lineB++
		}
	}
	for i := 0; i < len(ops); {
		if ops[i].kind == ' ' {
			advance(ops[i])
			i++
			continue
		}
		start := i - context
		if start < 0 {
			start = 0
		}
		end, last := i, i
		for end < len(ops) && end-last <= 2*context {
			if ops[end].kind != ' ' {
				last = end
			}
			end++
		}
		if end = last + 1 + context; end > len(ops) {
			end = len(ops)
		}
		fromA, fromB, countA, countB := lineA-(i-start), lineB-(i-start), 0, 0
		for _, op := range ops[start:end] {
			if op.kind != '+' {
				countA++
			}
			if op.kind != '-' {
				countB++
			}
		}
		fmt.Fprintf(&out, "@@ -%d,%d +%d,%d @@\n", fromA, countA, fromB, countB)
		for _, op := range ops[start:end] {
			out.WriteByte(op.kind)
			out.WriteString(op.text)
			out.WriteByte('\n')
		}
		for ; i < end; i++ {
			advance(ops[i])
		}
	}
	return out.String()
}

type diffOp struct {
	kind byte
	text string
}

func diffLines(a, b []string) []diffOp {
	const maxEdits = 2000
	var head, tail []diffOp
	for len(a) > 0 && len(b) > 0 && a[0] == b[0] {
		head = append(head, diffOp{' ', a[0]})
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && a[len(a)-1] == b[len(b)-1] {
		tail = append(tail, diffOp{' ', a[len(a)-1]})
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	n, m := len(a), len(b)
	limit := n + m
	if limit > maxEdits {
		limit = maxEdits
	}
	v := make([]int, 2*limit+2)
	at := func(k int) int { return k + limit }
	var trace [][]int
	found := false
	for d := 0; d <= limit && !found; d++ {
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[at(k-1)] < v[at(k+1)]) {
				x = v[at(k+1)]
			} else {
				x = v[at(k-1)] + 1
			}
			for x < n && x-k < m && a[x] == b[x-k] {
				x++
			}
			v[at(k)] = x
			if x >= n && x-k >= m {
				found = true
				break
			}
		}
		trace = append(trace, append([]int(nil), v[at(-d):at(d)+1]...))
	}

	var mid []diffOp
	if found {
		x, y := n, m
		for d := len(trace) - 1; d > 0; d-- {
			prev := trace[d-1]
			get := func(k int) int {
				if k < -(d-1) || k > d-1 {
					return -1
				}
				return prev[k+d-1]
			}
			k := x - y
			down := k == -d || (k != d && get(k-1) < get(k+1))
			pk := k - 1
			if down {
				pk = k + 1
			}
			px := get(pk)
			for (down && x > px) || (!down && y > px-pk) {
				mid = append(mid, diffOp{' ', a[x-1]})
				x--
				y--
			}
			if down {
				mid = append(mid, diffOp{'+', b[y-1]})
				y--
			} else {
				mid = append(mid, diffOp{'-', a[x-1]})
				x--
			}
		}
		for ; x > 0; x-- {
			mid = append(mid, diffOp{' ', a[x-1]})
		}
	} else {
		for i := m - 1; i >= 0; i-- {
			mid = append(mid, diffOp{'+', b[i]})
		}
		for i := n - 1; i >= 0; i-- {
			mid = append(mid, diffOp{'-', a[i]})
		}
	}
	ops := head
	for i := len(mid) - 1; i >= 0; i-- {
		ops = append(ops, mid[i])
	}
	for i := len(tail) - 1; i >= 0; i-- {
		ops = append(ops, tail[i])
	}
	return ops
}
