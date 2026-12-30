package filternet

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"math"
	"regexp"
	"sort"
	"strings"
)

var bidiTokenRE = regexp.MustCompile(`https?://[^\s\)\],،؛]+|(?:/[A-Za-z0-9._-]+){2,}|~?\d+(?:[.,-]\d+)?(?:\s*(?:Mbps|Gbps|Kbps|KB|MB|GB|ms|B|%))|[+-]\d+(?:\.\d+)?(?:\s*(?:ms|Mbps|%))?|(?:(?:[A-Za-z][A-Za-z0-9._+-]*|\d+(?:[.-]\d+)*)(?:[/:,](?:[A-Za-z0-9._+-]+|\d+))+)|(?:[A-Za-z][A-Za-z0-9._+-]*(?:\s+(?:\+\s*)?(?:[A-Za-z][A-Za-z0-9._+-]*|\d+(?:[.-]\d+)*)){1,3})|\b[A-Za-z][A-Za-z0-9._+-]*\b|\b\d+(?:\.\d+)+\b`)

func EmbeddedFontCSS() template.CSS {
	return template.CSS(
		`@font-face{font-family:"FNVazir";src:url("data:font/woff2;base64,` + embeddedVazirmatnVarWOFF2 + `") format("woff2");font-weight:100 900;font-style:normal;font-display:swap;}` +
			`@font-face{font-family:"FNMono";src:url("data:font/woff2;base64,` + embeddedJetBrainsRegWOFF2 + `") format("woff2");font-weight:400;font-style:normal;font-display:swap;}` +
			`@font-face{font-family:"FNMono";src:url("data:font/woff2;base64,` + embeddedJetBrainsBoldWOFF2 + `") format("woff2");font-weight:700;font-style:normal;font-display:swap;}`,
	)
}

func embeddedFontCSS() template.CSS {
	return EmbeddedFontCSS()
}

func formatBidiHTML(s string) template.HTML {
	matches := bidiTokenRE.FindAllStringIndex(s, -1)
	if len(matches) == 0 {
		return template.HTML(html.EscapeString(s))
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		start, end := m[0], m[1]
		if start > last {
			b.WriteString(html.EscapeString(s[last:start]))
		}
		tok := s[start:end]
		trimmed := strings.TrimRight(tok, ".,;:!?")
		suffix := tok[len(trimmed):]
		if trimmed != "" {
			b.WriteString(`<bdi dir="ltr" class="bidi-ltr">`)
			b.WriteString(html.EscapeString(trimmed))
			b.WriteString(`</bdi>`)
		}
		if suffix != "" {
			b.WriteString(html.EscapeString(suffix))
		}
		last = end
	}
	if last < len(s) {
		b.WriteString(html.EscapeString(s[last:]))
	}
	return template.HTML(b.String())
}

func formatBidiSlice(items []string) []template.HTML {
	if len(items) == 0 {
		return nil
	}
	out := make([]template.HTML, len(items))
	for i, s := range items {
		out[i] = formatBidiHTML(s)
	}
	return out
}

func formatPlainSlice(items []string) []template.HTML {
	if len(items) == 0 {
		return nil
	}
	out := make([]template.HTML, len(items))
	for i, s := range items {
		out[i] = template.HTML(html.EscapeString(s))
	}
	return out
}

type htmlRow struct {
	Key    string
	ValA   string
	ValB   string
	Status string
	OK     bool
	OKFlag string
}

type evasionCard struct {
	Key      string
	Label    string
	Outcome  string
	TCPMs    string
	TLSMs    string
	StateCls string
	Badge    string
}

type layerCard struct {
	LabelFA string
	LabelEN string
	Score   int
	Color   string
}

type htmlViewData struct {
	Report            *Report
	FontCSS           template.CSS
	LogoSVG           template.HTML
	FaviconURI        template.URL
	InitialLang       string
	InitialDir        string
	VerdictClass      string
	ScoreColor        string
	ScoreRingSVG      template.HTML
	SpeedSVG          template.HTML
	LayerCards        []layerCard
	EvasionCards      []evasionCard
	RealitySNIs       []RealitySNIResult
	BestRealitySNI    string
	FindingsFAHTML    []template.HTML
	FindingsENHTML    []template.HTML
	PlaybookFAHTML    []template.HTML
	PlaybookENHTML    []template.HTML
	DNSRows           []htmlRow
	ProtoRows         []htmlRow
	DPIRows           []htmlRow
	FastlyRows        []htmlRow
	CloudRows         []htmlRow
	HiddifyJSON       string
	XrayJSON          string
	ShareSummaryFA    string
	ShareSummaryEN    string
	RawJSON           string
	IRSamplesN        int
	EXTSamplesN       int
	HasCloud          bool
	HasRealitySNIs    bool
	HasEvasionCards   bool
	SignedLatencyDiff string
	DomesticLabelEN   string
	DomesticLabelFA   string
	IPv6StatusLabel   string
	IPv6OK            bool
	WSStatusLabel     string
	WSOK              bool
	GatewayMeasured   bool
}

func RenderHTMLBytes(rep *Report) ([]byte, error) {
	if rep == nil {
		return nil, fmt.Errorf("nil report")
	}
	vd := buildHTMLViewData(rep)
	tpl, err := template.New("report").Parse(forensicReportHTMLTemplate)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, vd); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func scoreColor(score int) string {
	if score < 50 {
		return "#F43F5E"
	}
	if score < 80 {
		return "#F59E0B"
	}
	return "#10B981"
}

func okFlag(ok bool) string {
	if ok {
		return "1"
	}
	return "0"
}

func buildScoreRingSVG(score int, col string) string {
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	const r = 46.0
	circ := 2.0 * math.Pi * r
	offset := circ * (1.0 - float64(score)/100.0)
	return fmt.Sprintf(
		`<svg viewBox="0 0 120 120" dir="ltr" class="score-ring" role="img" aria-label="Health score %d out of 100">`+
			`<circle cx="60" cy="60" r="%.1f" class="ring-track" stroke-width="10" fill="none"/>`+
			`<circle cx="60" cy="60" r="%.1f" stroke="%s" stroke-width="10" fill="none" stroke-linecap="round" stroke-dasharray="%.2f" stroke-dashoffset="%.2f" transform="rotate(-90 60 60)"/>`+
			`<text x="60" y="57" text-anchor="middle" direction="ltr" unicode-bidi="bidi-override" class="ring-num" fill="%s">%d</text>`+
			`<text x="60" y="75" text-anchor="middle" direction="ltr" unicode-bidi="bidi-override" class="ring-sub">/ 100</text>`+
			`</svg>`,
		score, r, r, html.EscapeString(col), circ, offset, html.EscapeString(col), score,
	)
}

func buildHTMLViewData(rep *Report) htmlViewData {
	lang := rep.Lang
	if lang != "en" {
		lang = "fa"
	}
	dir := "rtl"
	if lang == "en" {
		dir = "ltr"
	}
	vClass := "warn"
	if rep.Summary.CensorshipSeverity == "EXTREME" || rep.Summary.CensorshipSeverity == "HIGH" {
		vClass = "danger"
	} else if rep.Summary.CensorshipSeverity == "LOW" {
		vClass = "good"
	}
	sCol := scoreColor(rep.Summary.HealthScore)

	ls := rep.Summary.LayerScores
	if ls == (LayerScoreBreakdown{}) {
		ls = LayerScoreBreakdown{
			DNS:          100,
			EncryptedDNS: 100,
			Transport:    100,
			DPI:          100,
			CDNCloud:     100,
			Speed:        100,
		}
	}
	layerCards := []layerCard{
		{LabelFA: "DNS خام", LabelEN: "Plain DNS", Score: ls.DNS, Color: scoreColor(ls.DNS)},
		{LabelFA: "DNS رمزنگاری", LabelEN: "Encrypted DNS", Score: ls.EncryptedDNS, Color: scoreColor(ls.EncryptedDNS)},
		{LabelFA: "انتقال و UDP", LabelEN: "Transport / UDP", Score: ls.Transport, Color: scoreColor(ls.Transport)},
		{LabelFA: "DPI و TLS", LabelEN: "DPI / TLS", Score: ls.DPI, Color: scoreColor(ls.DPI)},
		{LabelFA: "CDN و ابر", LabelEN: "CDN & Cloud", Score: ls.CDNCloud, Color: scoreColor(ls.CDNCloud)},
		{LabelFA: "سرعت و تأخیر", LabelEN: "Speed / RTT", Score: ls.Speed, Color: scoreColor(ls.Speed)},
	}

	evSpecs := []struct {
		key   string
		label string
	}{
		{"x_normal", "normal"},
		{"x_clean_sni_reality", "clean_sni_reality"},
		{"x_hdr_mid_sni", "hdr_mid_sni"},
		{"x_split_5b", "split_5b"},
		{"x_rec_hdr_split", "rec_hdr_split"},
		{"x_sni_end_shift", "sni_end_shift"},
		{"x_split_2b", "split_2b"},
		{"x_rec_split_10", "rec_split_10"},
		{"x_sni_mixed_case", "sni_upper_mixed"},
		{"x_tls12_normal", "tls12_normal"},
		{"x_pad_before_sni", "pad_before_sni"},
		{"x_rec_split_2", "rec_split_2"},
		{"x_rec_split_5", "rec_split_5"},
		{"x_ech_grease", "ech_grease"},
		{"cf_clean_rec_split_2", "cf_rec_split_2"},
	}
	var evasionCards []evasionCard
	for _, sp := range evSpecs {
		r, ok := rep.DPI[sp.key]
		if !ok {
			continue
		}
		cls := "ev-timeout"
		badge := "DROP"
		if r.OK {
			cls = "ev-ok"
			badge = "PASS"
		} else if r.Outcome == "TCP_RST_INJECTED" {
			cls = "ev-rst"
			badge = "RST"
		} else if strings.HasPrefix(r.Outcome, "RAW_HTTP_") {
			cls = "ev-http"
			badge = "302/HTTP"
		} else if strings.HasPrefix(r.Outcome, "TLS_ALERT_") {
			cls = "ev-http"
			badge = "ALERT"
		}
		evasionCards = append(evasionCards, evasionCard{
			Key:      sp.key,
			Label:    sp.label,
			Outcome:  r.Outcome,
			TCPMs:    fmt.Sprintf("%.0f", r.TCPMs),
			TLSMs:    fmt.Sprintf("%.0f", r.TLSMs),
			StateCls: cls,
			Badge:    badge,
		})
	}

	var dnsKeys []string
	for k := range rep.DNS {
		dnsKeys = append(dnsKeys, k)
	}
	sort.Strings(dnsKeys)
	dnsRows := make([]htmlRow, 0, len(dnsKeys))
	for _, k := range dnsKeys {
		r := rep.DNS[k]
		ok := strings.HasPrefix(r.Verdict, "OK")
		dnsRows = append(dnsRows, htmlRow{
			Key:    k,
			ValA:   fmt.Sprintf("%s:%d/%s", r.Server, r.Port, strings.ToUpper(r.Proto)),
			ValB:   fmt.Sprintf("%.1f ms", r.RTTMs),
			Status: r.Verdict,
			OK:     ok,
			OKFlag: okFlag(ok),
		})
	}

	p := rep.Protocols
	ipv6Label := "NO_ROUTE"
	if p.IPv6Check.Reachable {
		ipv6Label = fmt.Sprintf("OK (%.0f ms)", p.IPv6Check.RTTMs)
	} else if p.IPv6Check.Supported {
		ipv6Label = "BLOCKED"
	}
	wsLabel := "DROP"
	if p.WSUpgradeCF.OK {
		wsLabel = fmt.Sprintf("HTTP %d (%.0f ms)", p.WSUpgradeCF.HTTPCode, p.WSUpgradeCF.RTTMs)
	} else if p.WSUpgradeCF.HTTPCode > 0 {
		wsLabel = fmt.Sprintf("HTTP %d", p.WSUpgradeCF.HTTPCode)
	}

	protoRows := []htmlRow{
		{Key: "PortQuiz TCP (443 / 853 / 51820)", ValA: p.PortQuizIP, ValB: fmt.Sprintf("%.0f / %.0f / %.0f ms", p.PortQuiz443.RTTMs, p.PortQuiz853.RTTMs, p.PortQuiz51820.RTTMs), Status: fmt.Sprintf("%t / %t / %t", p.PortQuiz443.OK, p.PortQuiz853.OK, p.PortQuiz51820.OK), OK: p.PortQuiz443.OK && p.PortQuiz853.OK && p.PortQuiz51820.OK},
		{Key: "PortQuiz Alt HTTPS (2083 / 8443)", ValA: p.PortQuizIP, ValB: fmt.Sprintf("%.0f / %.0f ms", p.PortQuiz2083.RTTMs, p.PortQuiz8443.RTTMs), Status: boolPairLabel(p.PortQuiz2083.OK, p.PortQuiz8443.OK), OK: p.PortQuiz2083.OK && p.PortQuiz8443.OK},
		{Key: "DoT TLS 853 (1.1.1.1 / AdGuard)", ValA: "TCP/853", ValB: fmt.Sprintf("%.0f / %.0f ms", p.DoT1111.RTTMs, p.DoTAdGuard.RTTMs), Status: boolPairLabel(p.DoT1111.TLSOK, p.DoTAdGuard.TLSOK), OK: p.DoT1111.TLSOK || p.DoTAdGuard.TLSOK},
		{Key: "DoQ UDP 853 (AdGuard QUIC)", ValA: "94.140.14.14:853", ValB: fmt.Sprintf("%.0f ms (%d B)", p.DoQAdGuard853.RTTMs, p.DoQAdGuard853.Bytes), Status: passOrBlocked(p.DoQAdGuard853.OK, p.DoQAdGuard853.Err), OK: p.DoQAdGuard853.OK},
		{Key: "HTTP/3 QUIC UDP 443 (Cloudflare)", ValA: "104.16.132.229:443", ValB: fmt.Sprintf("%.0f ms (%d B)", p.QUICCF443.RTTMs, p.QUICCF443.Bytes), Status: passOrBlocked(p.QUICCF443.OK, p.QUICCF443.Err), OK: p.QUICCF443.OK},
		{Key: "Bare-IP DoH 1.1.1.1 (H1 / H2)", ValA: "HTTPS/443", ValB: fmt.Sprintf("HTTP %d / %d", p.DoHIP1111.HTTPCode, p.DoHIP1111H2.HTTPCode), Status: boolPairLabel(p.DoHIP1111.OK, p.DoHIP1111H2.OK), OK: p.DoHIP1111.OK || p.DoHIP1111H2.OK},
		{Key: "Bare-IP DoH Alt (8.8.8.8 / 9.9.9.9 H2 / AdGuard)", ValA: "RFC 8484", ValB: fmt.Sprintf("%d / %d / %d", p.DoHIP8888.HTTPCode, p.DoHIP9999.HTTPCode, p.DoHIPAdGuard.HTTPCode), Status: fmt.Sprintf("%t / %t / %t", p.DoHIP8888.OK, p.DoHIP9999.OK, p.DoHIPAdGuard.OK), OK: p.DoHIP8888.OK || p.DoHIP9999.OK || p.DoHIPAdGuard.OK},
		{Key: "Domain DoH (cloudflare-dns.com / dns.google)", ValA: "HTTPS SNI", ValB: fmt.Sprintf("HTTP %d / %d", p.DoHDomainCF.HTTPCode, p.DoHDomainGoogle.HTTPCode), Status: boolPairLabel(p.DoHDomainCF.OK, p.DoHDomainGoogle.OK), OK: p.DoHDomainCF.OK || p.DoHDomainGoogle.OK},
		{Key: "NTP Time Sync (Google / Cloudflare)", ValA: "UDP/123", ValB: fmt.Sprintf("%.0f / %.0f ms", p.NTPGoogle.RTTMs, p.NTPCloudflare.RTTMs), Status: boolPairLabel(p.NTPGoogle.OK, p.NTPCloudflare.OK), OK: p.NTPGoogle.OK && p.NTPCloudflare.OK},
		{Key: "WebSocket Upgrade (Cloudflare CDN)", ValA: "104.16.132.229:443", ValB: fmt.Sprintf("%.0f ms", p.WSUpgradeCF.RTTMs), Status: wsLabel, OK: p.WSUpgradeCF.OK},
		{Key: "IPv6 Direct Reachability", ValA: p.IPv6Check.Target, ValB: fmt.Sprintf("%.0f ms", p.IPv6Check.RTTMs), Status: ipv6Label, OK: p.IPv6Check.Reachable},
	}
	for i := range protoRows {
		protoRows[i].OKFlag = okFlag(protoRows[i].OK)
	}

	dpiOrder := []string{
		"synthetic_hetzner_404", "synthetic_vultr_404", "synthetic_hetzner_ctrl",
		"x_normal", "x_ech_grease", "cf_clean_rec_split_2",
		"x_hdr_mid_sni", "x_split_5b", "x_rec_hdr_split", "x_sni_end_shift",
		"x_split_2b", "x_rec_split_10", "x_sni_mixed_case", "x_tls12_normal",
		"x_pad_before_sni", "x_clean_sni_reality", "x_rec_split_2", "x_rec_split_5",
		"do_spaces_normal", "do_spaces_split_2b", "do_spaces_rec_split_2",
		"do_spaces_rec_hdr_split", "do_spaces_sni_mixed", "cloudflare_tls",
	}
	var dpiRows []htmlRow
	for _, k := range dpiOrder {
		if r, ok := rep.DPI[k]; ok {
			dpiRows = append(dpiRows, htmlRow{
				Key:    k,
				ValA:   fmt.Sprintf("TCP %.1f ms", r.TCPMs),
				ValB:   fmt.Sprintf("TLS %.1f ms", r.TLSMs),
				Status: r.Outcome,
				OK:     r.OK,
				OKFlag: okFlag(r.OK),
			})
		}
	}
	if rep.HTTPBlock.BlockSig != "" || rep.HTTPBlock.Status != 0 {
		httpBlocked := isConfirmedHTTPBlockSig(rep.HTTPBlock.BlockSig)
		statusText := nonEmpty(rep.HTTPBlock.BlockSig, "CLEAN")
		if rep.HTTPBlock.BlockSig != "" && !httpBlocked {
			statusText = rep.HTTPBlock.BlockSig + " (ORIGIN)"
		}
		dpiRows = append(dpiRows, htmlRow{
			Key:    "http_80_blockpage_check",
			ValA:   "TCP/80",
			ValB:   fmt.Sprintf("HTTP %d", rep.HTTPBlock.Status),
			Status: statusText,
			OK:     !httpBlocked,
			OKFlag: okFlag(!httpBlocked),
		})
	}
	dpiRows = append(dpiRows, htmlRow{
		Key:    "cloudflare_https_origin",
		ValA:   "104.16.132.229:443",
		ValB:   fmt.Sprintf("%.0f ms", rep.HTTPSStatus.ElapsedMs),
		Status: fmt.Sprintf("HTTP %d", rep.HTTPSStatus.HTTPCode),
		OK:     rep.HTTPSStatus.OK,
		OKFlag: okFlag(rep.HTTPSStatus.OK),
	})

	fastlyOrder := []string{
		"151.101.18.132_4k", "151.101.18.132_20k", "146.75.118.132_20k", "151.101.130.132_20k",
		"151.101.18.132_full", "151.101.130.132_full", "151.101.66.132_full", "146.75.118.132_full",
		"151.101.2.132_full", "151.101.194.132_full",
	}
	var fastlyRows []htmlRow
	for _, k := range fastlyOrder {
		if fr, ok := rep.Fastly[k]; ok {
			fastlyRows = append(fastlyRows, htmlRow{
				Key:    k,
				ValA:   fmt.Sprintf("%d B", fr.Bytes),
				ValB:   fmt.Sprintf("%.2f Mbps", fr.Mbps),
				Status: fmt.Sprintf("rc=%d (%s)", fr.RC, fr.StallStage),
				OK:     !fr.Stalled,
				OKFlag: okFlag(!fr.Stalled),
			})
		}
	}

	var cloudKeys []string
	for k := range rep.Cloud {
		cloudKeys = append(cloudKeys, k)
	}
	sort.Strings(cloudKeys)
	cloudRows := make([]htmlRow, 0, len(cloudKeys))
	for _, k := range cloudKeys {
		cr := rep.Cloud[k]
		rtt := cr.TLSMs
		if rtt == 0 {
			rtt = cr.TCPMs
		}
		cloudRows = append(cloudRows, htmlRow{
			Key:    k,
			ValA:   "TCP/443",
			ValB:   fmt.Sprintf("%.1f ms", rtt),
			Status: cr.Outcome,
			OK:     cr.OK,
			OKFlag: okFlag(cr.OK),
		})
	}

	diffStr := fmt.Sprintf("%.1f ms", rep.Speedtest.LatencyDiffMs)
	if rep.Speedtest.LatencyDiffMs >= 0 {
		diffStr = "+" + diffStr
	}
	rawBytes, _ := json.MarshalIndent(rep, "", "  ")
	return htmlViewData{
		Report:            rep,
		FontCSS:           embeddedFontCSS(),
		LogoSVG:           BrandLogoHTML(),
		FaviconURI:        BrandLogoDataURI(),
		InitialLang:       lang,
		InitialDir:        dir,
		VerdictClass:      vClass,
		ScoreColor:        sCol,
		ScoreRingSVG:      template.HTML(buildScoreRingSVG(rep.Summary.HealthScore, sCol)),
		SpeedSVG:          template.HTML(buildSpeedSVG(rep.Speedtest.Domestic.SamplesMbps, rep.Speedtest.International.SamplesMbps)),
		LayerCards:        layerCards,
		EvasionCards:      evasionCards,
		RealitySNIs:       p.RealitySNIs,
		BestRealitySNI:    nonEmpty(rep.Summary.RecommendedRealitySNI, "cloudflare.com"),
		FindingsFAHTML:    formatBidiSlice(rep.Summary.FindingsFA),
		FindingsENHTML:    formatPlainSlice(rep.Summary.FindingsEN),
		PlaybookFAHTML:    formatBidiSlice(rep.Summary.AggressivePlaybookFA),
		PlaybookENHTML:    formatPlainSlice(rep.Summary.AggressivePlaybookEN),
		DNSRows:           dnsRows,
		ProtoRows:         protoRows,
		DPIRows:           dpiRows,
		FastlyRows:        fastlyRows,
		CloudRows:         cloudRows,
		HiddifyJSON:       BuildHiddifySnippetJSON(rep.Summary),
		XrayJSON:          BuildXrayFragmentJSON(rep.Summary),
		ShareSummaryFA:    BuildShareSummary(rep, "fa"),
		ShareSummaryEN:    BuildShareSummary(rep, "en"),
		RawJSON:           string(rawBytes),
		IRSamplesN:        len(rep.Speedtest.Domestic.SamplesMbps),
		EXTSamplesN:       len(rep.Speedtest.International.SamplesMbps),
		HasCloud:          len(cloudRows) > 0,
		HasRealitySNIs:    len(p.RealitySNIs) > 0,
		HasEvasionCards:   len(evasionCards) > 0,
		SignedLatencyDiff: diffStr,
		DomesticLabelEN:   nonEmpty(rep.RegionLabelEN, "Domestic"),
		DomesticLabelFA:   nonEmpty(rep.RegionLabelFA, "داخل کشور"),
		IPv6StatusLabel:   ipv6Label,
		IPv6OK:            p.IPv6Check.Reachable,
		WSStatusLabel:     wsLabel,
		WSOK:              p.WSUpgradeCF.OK,
		GatewayMeasured:   IsGatewayMeasured(rep.Speedtest.LocalGateway),
	}
}

func boolPairLabel(a, b bool) string {
	return fmt.Sprintf("%t / %t", a, b)
}

func passOrBlocked(ok bool, errMsg string) string {
	if ok {
		return "OK"
	}
	if errMsg == "" {
		return "BLOCKED / TIMEOUT"
	}
	if len(errMsg) > 48 {
		return errMsg[:48] + "..."
	}
	return errMsg
}

func nonEmpty(v, fb string) string {
	if v != "" {
		return v
	}
	return fb
}

func buildSpeedSVG(ir, ext []float64) string {
	const w, h = 680.0, 190.0
	const padL, padR, padT, padB = 46.0, 18.0, 16.0, 26.0
	plotW := w - padL - padR
	plotH := h - padT - padB

	maxVal := 10.0
	for _, v := range ir {
		if v > maxVal {
			maxVal = v
		}
	}
	for _, v := range ext {
		if v > maxVal {
			maxVal = v
		}
	}
	maxVal = math.Ceil(maxVal*1.15/5.0) * 5.0
	if maxVal < 5.0 {
		maxVal = 5.0
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg viewBox="0 0 %.0f %.0f" dir="ltr" class="spd-svg" role="img" aria-label="Domestic vs International throughput curve">`, w, h))
	for step := 0; step <= 4; step++ {
		frac := float64(step) / 4.0
		y := padT + plotH*(1.0-frac)
		val := maxVal * frac
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" class="svg-grid" stroke-width="1"/>`, padL, y, w-padR, y))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="end" class="svg-label" font-size="10.5" font-family="FNMono, ui-monospace, monospace">%.0f</text>`, padL-8, y+3.5, val))
	}

	drawSeries := func(vals []float64, stroke, fill string, dashed bool) {
		if len(vals) == 0 {
			return
		}
		pts := make([]string, 0, len(vals))
		area := make([]string, 0, len(vals)+2)
		n := len(vals)
		for i, v := range vals {
			x := padL + plotW*0.5
			if n > 1 {
				x = padL + (float64(i)/float64(n-1))*plotW
			}
			y := padT + plotH*(1.0-(v/maxVal))
			pt := fmt.Sprintf("%.1f,%.1f", x, y)
			pts = append(pts, pt)
			area = append(area, pt)
		}
		if fill != "" && len(vals) > 1 {
			area = append([]string{fmt.Sprintf("%.1f,%.1f", padL, padT+plotH)}, area...)
			area = append(area, fmt.Sprintf("%.1f,%.1f", padL+plotW, padT+plotH))
			b.WriteString(fmt.Sprintf(`<polygon points="%s" fill="%s" opacity="0.16"/>`, strings.Join(area, " "), html.EscapeString(fill)))
		}
		dashAttr := ""
		if dashed {
			dashAttr = ` stroke-dasharray="7,4"`
		}
		if len(vals) == 1 {
			x := padL + plotW*0.5
			y := padT + plotH*(1.0-(vals[0]/maxVal))
			b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="4.5" fill="%s"/>`, x, y, stroke))
		} else {
			b.WriteString(fmt.Sprintf(`<polyline fill="none" stroke="%s" stroke-width="2.8" stroke-linejoin="round" stroke-linecap="round"%s points="%s"/>`, stroke, dashAttr, strings.Join(pts, " ")))
		}
	}

	drawSeries(ir, "#22D3EE", "#22D3EE", false)
	drawSeries(ext, "#F43F5E", "#F43F5E", true)

	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" class="svg-axis" stroke-width="1.4"/>`, padL, padT+plotH, w-padR, padT+plotH))
	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" class="svg-label" font-size="10.5" font-family="FNMono, ui-monospace, monospace">0s</text>`, padL, h-6))
	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" text-anchor="end" class="svg-label" font-size="10.5" font-family="FNMono, ui-monospace, monospace">Mbps / End</text>`, w-padR, h-6))
	b.WriteString(`</svg>`)
	return b.String()
}

const forensicReportHTMLTemplate = `<!DOCTYPE html>
<html lang="{{.InitialLang}}" dir="{{.InitialDir}}" data-theme="dark" id="doc-root">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Report.App}} v{{.Report.Version}} Forensic Report — {{.Report.ReportID}}</title>
<link rel="icon" type="image/svg+xml" href="{{.FaviconURI}}">
<style>
{{.FontCSS}}
:root, [data-theme="dark"] {
  --font-sans: "FNVazir", "Vazirmatn", -apple-system, BlinkMacSystemFont, "Segoe UI", Tahoma, sans-serif;
  --font-mono: "FNMono", "JetBrains Mono", ui-monospace, "Cascadia Code", Consolas, monospace;
  --chip-bg: rgba(148, 163, 184, 0.14);
  --chip-bd: rgba(148, 163, 184, 0.22);
  --bg: #070B14;
  --bg-grad: radial-gradient(circle at 12% 0%, #101D38 0%, #070B14 55%);
  --surface: #0F172A;
  --surface-2: #162036;
  --surface-3: #0B1120;
  --ink: #F1F5F9;
  --muted: #94A3B8;
  --border: #23324D;
  --border-strong: #33486C;
  --cyan: #22D3EE;
  --emerald: #10B981;
  --amber: #F59E0B;
  --coral: #F43F5E;
  --violet: #8B5CF6;
  --ok-bg: rgba(16, 185, 129, 0.14);
  --ok-fg: #34D399;
  --ok-bd: rgba(16, 185, 129, 0.42);
  --bad-bg: rgba(244, 63, 94, 0.14);
  --bad-fg: #FB7185;
  --bad-bd: rgba(244, 63, 94, 0.42);
  --warn-bg: rgba(245, 158, 11, 0.14);
  --warn-fg: #FBBF24;
  --warn-bd: rgba(245, 158, 11, 0.42);
  --info-bg: rgba(34, 211, 238, 0.12);
  --info-fg: #67E8F9;
  --info-bd: rgba(34, 211, 238, 0.35);
  --shadow: 0 10px 28px rgba(0, 0, 0, 0.38);
  --grid-line: rgba(148, 163, 184, 0.14);
  --axis-line: #475569;
  --ring-track: #1E293B;
}
[data-theme="light"] {
  --chip-bg: rgba(15, 23, 42, 0.06);
  --chip-bd: rgba(15, 23, 42, 0.12);
  --bg: #F3F6FB;
  --bg-grad: radial-gradient(circle at 12% 0%, #E0EEFF 0%, #F3F6FB 55%);
  --surface: #FFFFFF;
  --surface-2: #F8FAFC;
  --surface-3: #0F172A;
  --ink: #0F172A;
  --muted: #475569;
  --border: #CBD5E1;
  --border-strong: #94A3B8;
  --cyan: #0891B2;
  --emerald: #059669;
  --amber: #D97706;
  --coral: #E11D48;
  --violet: #7C3AED;
  --ok-bg: #DCFCE7;
  --ok-fg: #065F46;
  --ok-bd: #86EFAC;
  --bad-bg: #FFE4E6;
  --bad-fg: #9F1239;
  --bad-bd: #FDA4AF;
  --warn-bg: #FEF3C7;
  --warn-fg: #92400E;
  --warn-bd: #FCD34D;
  --info-bg: #E0F2FE;
  --info-fg: #075985;
  --info-bd: #7DD3FC;
  --shadow: 0 6px 20px rgba(15, 23, 42, 0.08);
  --grid-line: rgba(71, 85, 105, 0.16);
  --axis-line: #334155;
  --ring-track: #E2E8F0;
}
* { box-sizing: border-box; }
html, body {
  max-width: 100%;
  overflow-x: hidden;
}
body {
  margin: 0;
  padding: 18px;
  background: var(--bg);
  background-image: var(--bg-grad);
  background-attachment: fixed;
  color: var(--ink);
  font-family: var(--font-sans);
  font-feature-settings: "ss01" off;
  line-height: 1.58;
  -webkit-font-smoothing: antialiased;
  text-rendering: optimizeLegibility;
}
[dir="rtl"] body { line-height: 1.72; }
.mono {
  font-family: var(--font-mono);
  font-variant-numeric: tabular-nums;
  direction: ltr;
  unicode-bidi: isolate;
}
.bidi-ltr {
  direction: ltr;
  unicode-bidi: isolate;
  font-family: var(--font-mono);
  font-variant-numeric: tabular-nums;
  font-size: 0.87em;
  padding: 1px 5px;
  margin: 0 1px;
  border-radius: 5px;
  background: var(--chip-bg);
  border: none;
  white-space: normal;
  word-break: break-word;
}
.meta-ltr {
  direction: ltr;
  unicode-bidi: isolate;
  text-align: left;
}
[dir="rtl"] .meta-ltr { text-align: right; }
.speed-val {
  direction: ltr;
  unicode-bidi: isolate;
  display: inline-block;
  font-family: var(--font-mono);
  font-variant-numeric: tabular-nums;
}
.nowrap {
  white-space: nowrap;
  direction: ltr;
  unicode-bidi: isolate;
}
.wrap {
  max-width: 1180px;
  width: 100%;
  min-width: 0;
  margin: 0 auto;
}
.topbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 12px 16px;
  margin-bottom: 16px;
  box-shadow: var(--shadow);
  min-width: 0;
  max-width: 100%;
}
.brand-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  min-width: 0;
  max-width: 100%;
}
.brand-logo {
  width: 32px;
  height: 32px;
  flex: none;
  display: inline-flex;
  border-radius: 9px;
  filter: drop-shadow(0 4px 12px rgba(34, 211, 238, 0.34));
}
.brand-logo svg {
  width: 100%;
  height: 100%;
  display: block;
}
.badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px 9px;
  font-size: 11px;
  font-weight: 800;
  border-radius: 999px;
  border: 1px solid var(--border-strong);
  background: var(--surface-2);
  color: var(--ink);
  max-width: 100%;
  white-space: nowrap;
  direction: ltr;
  unicode-bidi: isolate;
}
.badge-brand {
  background: linear-gradient(135deg, var(--cyan), var(--violet));
  border-color: transparent;
  color: #06101D;
}
.badge-ok { background: var(--ok-bg); color: var(--ok-fg); border-color: var(--ok-bd); }
.badge-bad { background: var(--bad-bg); color: var(--bad-fg); border-color: var(--bad-bd); }
.badge-warn { background: var(--warn-bg); color: var(--warn-fg); border-color: var(--warn-bd); }
.badge-info { background: var(--info-bg); color: var(--info-fg); border-color: var(--info-bd); }
.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  min-width: 0;
  max-width: 100%;
}
.btn {
  background: var(--surface-2);
  color: var(--ink);
  border: 1px solid var(--border-strong);
  border-radius: 9px;
  padding: 6px 11px;
  font-weight: 700;
  font-size: 12.5px;
  cursor: pointer;
  font-family: inherit;
  transition: transform 0.1s ease, border-color 0.15s ease;
}
.btn:hover { border-color: var(--cyan); }
.btn:active { transform: translateY(1px); }
.btn-accent {
  background: linear-gradient(135deg, var(--cyan), #38BDF8);
  color: #06101D;
  border-color: transparent;
  font-weight: 800;
}
.btn-active {
  background: var(--info-bg);
  color: var(--info-fg);
  border-color: var(--cyan);
}
.hero-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 16px;
  padding: 20px;
  margin-bottom: 16px;
  box-shadow: var(--shadow);
  position: relative;
  overflow: hidden;
  min-width: 0;
  max-width: 100%;
}
.hero-card::before {
  content: "";
  position: absolute;
  inset-inline: 0;
  top: 0;
  height: 4px;
}
.hero-card.danger::before { background: linear-gradient(90deg, var(--coral), var(--amber)); }
.hero-card.warn::before { background: linear-gradient(90deg, var(--amber), var(--cyan)); }
.hero-card.good::before { background: linear-gradient(90deg, var(--emerald), var(--cyan)); }
.hero-top {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 18px;
  min-width: 0;
  max-width: 100%;
}
.hero-main {
  flex: 1 1 240px;
  min-width: 0;
}
.hero-title {
  margin: 8px 0 6px 0;
  font-size: 24px;
  font-weight: 900;
  line-height: 1.3;
}
.ring-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 10px 14px;
  min-width: 144px;
}
.score-ring { width: 112px; height: 112px; display: block; }
.ring-track { stroke: var(--ring-track); }
.ring-num { font-size: 28px; font-weight: 700; font-family: var(--font-mono); font-variant-numeric: tabular-nums; }
.ring-sub { font-size: 11px; font-weight: 700; fill: var(--muted); font-family: var(--font-mono); font-variant-numeric: tabular-nums; }
.findings-list {
  margin: 12px 0 0 0;
  padding-inline-start: 20px;
}
.findings-list li {
  margin-bottom: 5px;
  font-size: 13.5px;
  color: var(--ink);
}
.layer-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 10px;
  margin-bottom: 16px;
}
.layer-card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 11px 12px;
  box-shadow: var(--shadow);
  min-width: 0;
}
.layer-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 800;
}
.layer-bar {
  height: 7px;
  background: var(--surface-2);
  border-radius: 999px;
  overflow: hidden;
  margin-top: 8px;
}
.layer-fill {
  height: 100%;
  border-radius: 999px;
}
.grid-3 {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
  margin-bottom: 16px;
}
.grid-2 {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 14px;
  margin-bottom: 16px;
}
.grid-3 > *, .grid-2 > * { min-width: 0; }
.card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  padding: 16px;
  margin-bottom: 16px;
  box-shadow: var(--shadow);
  min-width: 0;
  max-width: 100%;
}
.card-title {
  font-size: 15px;
  font-weight: 900;
  margin: 0 0 11px 0;
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  border-bottom: 1px solid var(--border);
  padding-bottom: 8px;
}
.metric-big {
  font-size: 26px;
  font-weight: 900;
  line-height: 1.15;
}
[dir="rtl"] .metric-big {
  text-align: right;
}
.muted {
  color: var(--muted);
  font-size: 12.5px;
}
.spd-box-ir {
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-inline-start: 4px solid #22D3EE;
  border-radius: 12px;
  padding: 13px 14px;
  min-width: 0;
  max-width: 100%;
}
.spd-box-ext {
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-inline-start: 4px solid #F43F5E;
  border-radius: 12px;
  padding: 13px 14px;
  min-width: 0;
  max-width: 100%;
}
.spd-svg {
  width: 100%;
  max-height: 205px;
  display: block;
}
.svg-grid { stroke: var(--grid-line); }
.svg-axis { stroke: var(--axis-line); }
.svg-label { fill: var(--muted); }
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  font-size: 12.5px;
  font-weight: 700;
  margin-top: 8px;
  color: var(--muted);
}
.dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 3px;
  vertical-align: middle;
  margin-inline-end: 6px;
}
.evasion-grid {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: 9px;
}
.ev-card {
  border-radius: 10px;
  padding: 9px 10px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  min-width: 0;
}
.ev-ok { border-color: var(--ok-bd); background: var(--ok-bg); }
.ev-rst { border-color: var(--bad-bd); background: var(--bad-bg); }
.ev-http { border-color: var(--warn-bd); background: var(--warn-bg); }
.ev-timeout { border-color: var(--border); background: var(--surface-2); opacity: 0.85; }
.ev-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  font-weight: 800;
}
.ev-name {
  word-break: break-word;
  color: var(--ink);
}
.ev-meta {
  font-size: 10.5px;
  color: var(--muted);
  margin-top: 4px;
}
.sni-strip {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 9px;
  margin-top: 12px;
}
.sni-card {
  background: var(--surface-2);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 9px 11px;
  min-width: 0;
  max-width: 100%;
}
.sni-best {
  border-color: var(--cyan);
  box-shadow: 0 0 0 1px var(--cyan);
}
.pill-row {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
  margin-top: 8px;
}
.playbook-card {
  background: var(--surface);
  border: 1px solid var(--emerald);
  border-radius: 14px;
  padding: 16px;
  margin-bottom: 16px;
  box-shadow: var(--shadow);
  min-width: 0;
  max-width: 100%;
}
.playbook-list {
  margin: 10px 0 12px 0;
  padding-inline-start: 20px;
  font-size: 13.5px;
  line-height: 1.75;
}
.tab-bar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.code-box {
  background: #0B1120;
  color: #A7F3D0;
  border: 1px solid #23324D;
  border-radius: 10px;
  padding: 12px 14px;
  margin: 0;
  font-size: 12px;
  font-family: var(--font-mono);
  overflow-x: auto;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  word-break: break-word;
  max-width: 100%;
  min-width: 0;
  direction: ltr;
  text-align: left;
  unicode-bidi: isolate;
}
#snip-summary {
  font-family: var(--font-sans);
  unicode-bidi: plaintext;
}
.filter-bar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 12px;
  padding: 10px 14px;
  margin-bottom: 14px;
  min-width: 0;
  max-width: 100%;
}
.search-input {
  background: var(--surface-2);
  color: var(--ink);
  border: 1px solid var(--border-strong);
  border-radius: 8px;
  padding: 6px 11px;
  font-size: 13px;
  min-width: 220px;
  font-family: inherit;
}
.search-input:focus {
  outline: none;
  border-color: var(--cyan);
}
details.card {
  padding: 0;
  overflow: hidden;
  min-width: 0;
  max-width: 100%;
}
details.card > summary {
  list-style: none;
  cursor: pointer;
  padding: 13px 16px;
  font-size: 14.5px;
  font-weight: 900;
  background: var(--surface);
  border-bottom: 1px solid var(--border);
  display: flex;
  justify-content: space-between;
  align-items: center;
}
details.card > summary::-webkit-details-marker { display: none; }
details.card > summary::after {
  content: "▾";
  color: var(--muted);
  font-size: 14px;
}
details.card:not([open]) > summary { border-bottom: none; }
[dir="ltr"] details.card:not([open]) > summary::after { content: "▸"; }
[dir="rtl"] details.card:not([open]) > summary::after { content: "◂"; }
.td-ltr {
  direction: ltr;
  unicode-bidi: isolate;
  text-align: left;
}
.td-num {
  direction: ltr;
  unicode-bidi: isolate;
  text-align: left;
  white-space: nowrap;
}
.tbl-wrap {
  overflow-x: auto;
  min-width: 0;
  max-width: 100%;
  padding: 8px 12px 12px 12px;
}
table {
  width: 100%;
  border-collapse: collapse;
  font-size: 11.5px;
}
th, td {
  border-bottom: 1px solid var(--border);
  padding: 6px 7px;
  text-align: start;
}
td:first-child { word-break: break-word; }
td .badge { white-space: normal; text-align: center; line-height: 1.25; border-radius: 6px; }
th {
  font-weight: 800;
  color: var(--muted);
  background: var(--surface-2);
}
.footer {
  border-top: 1px solid var(--border);
  padding: 14px 4px 4px 4px;
  margin-top: 10px;
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  color: var(--muted);
  min-width: 0;
  max-width: 100%;
  overflow-wrap: anywhere;
}
.footer .mono {
  overflow-wrap: anywhere;
  word-break: break-all;
  max-width: 100%;
}
.footer a { color: var(--cyan); font-weight: 700; text-decoration: none; overflow-wrap: anywhere; }
@media (max-width: 980px) {
  .layer-grid { grid-template-columns: repeat(3, 1fr); }
  .evasion-grid { grid-template-columns: repeat(3, 1fr); }
  .sni-strip { grid-template-columns: repeat(2, 1fr); }
}
@media (max-width: 720px) {
  body { padding: 8px; }
  .topbar { padding: 10px 12px; }
  .brand-row { max-width: 100%; }
  .brand-row .badge { white-space: normal; word-break: break-word; }
  .toolbar {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 6px;
    width: 100%;
  }
  .toolbar .btn-accent { grid-column: 1 / -1; }
  .tabs { width: 100%; }
  .tabs .btn { flex: 1 1 auto; text-align: center; }
  .btn { font-size: 11.5px; padding: 6px 9px; }
  .hero-card { padding: 14px; }
  .hero-top { flex-direction: column; align-items: stretch; }
  .ring-box { align-self: center; }
  .grid-3, .grid-2 { grid-template-columns: 1fr; }
  .layer-grid { grid-template-columns: repeat(2, 1fr); }
  .evasion-grid { grid-template-columns: repeat(2, 1fr); }
  .ev-name { font-size: 9.8px; }
  .sni-strip { grid-template-columns: 1fr; }
  .hero-title { font-size: 19px; }
  .metric-big { font-size: 21px; }
  .search-input { min-width: 0; width: 100%; }
  .code-box { font-size: 11px; }
  .tbl-wrap { padding: 6px 8px 10px 8px; }
  table { font-size: 10.5px; }
}
@media (max-width: 640px) {
  table.filterable thead { display: none; }
  table.filterable, table.filterable tbody { display: block; width: 100%; max-width: 100%; }
  table.filterable tbody tr {
    direction: ltr;
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    grid-template-areas:
      "key status"
      "vala valb";
    gap: 4px 10px;
    padding: 9px 10px;
    margin-bottom: 7px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 10px;
    min-width: 0;
    max-width: 100%;
  }
  table.filterable tbody td {
    display: block;
    border: none;
    padding: 0;
    min-width: 0;
    max-width: 100%;
  }
  table.filterable tbody td:nth-child(1) {
    grid-area: key;
    font-weight: 700;
    font-size: 11.2px;
    color: var(--ink);
    overflow-wrap: anywhere;
    word-break: break-word;
  }
  table.filterable tbody td:nth-child(2) {
    grid-area: vala;
    font-size: 10.2px;
    color: var(--muted);
    overflow-wrap: anywhere;
  }
  table.filterable tbody td:nth-child(3) {
    grid-area: valb;
    font-size: 10.2px;
    color: var(--muted);
    text-align: right;
    white-space: normal;
  }
  table.filterable tbody td:nth-child(4) {
    grid-area: status;
    align-self: start;
    justify-self: end;
    max-width: 145px;
  }
  table.filterable tbody td:nth-child(4) .badge {
    font-size: 9.8px;
    padding: 2px 6px;
    white-space: normal;
    word-break: break-word;
    text-align: center;
  }
}
@media print {
  [data-theme="dark"], [data-theme="light"], :root {
    --bg: #FFFFFF;
    --bg-grad: none;
    --surface: #FFFFFF;
    --surface-2: #F8FAFC;
    --ink: #0F172A;
    --muted: #475569;
    --border: #CBD5E1;
    --shadow: none;
    --grid-line: #E2E8F0;
    --axis-line: #334155;
    --ring-track: #E2E8F0;
  }
  body { background: #FFF; padding: 0; }
  .toolbar, .filter-bar, .tab-bar { display: none; }
  .card, .hero-card, .playbook-card, .layer-card { box-shadow: none; break-inside: avoid; }
}
</style>
</head>
<body>
<div class="wrap">
  <div class="topbar">
    <div class="brand-row">
      <span class="brand-logo" aria-hidden="true">{{.LogoSVG}}</span>
      <span class="badge badge-brand mono" dir="ltr">{{.Report.Brand}} / {{.Report.App}} v{{.Report.Version}}</span>
      <span class="badge mono" dir="ltr">{{.Report.ReportID}}</span>
      <span class="badge badge-info mono" dir="ltr">{{.Report.OS}}/{{.Report.Arch}}</span>
      {{if .Report.OperatorLabel}}<span class="badge mono" dir="ltr">{{.Report.OperatorLabel}}</span>{{end}}
      {{if .Report.Region}}<span class="badge mono" dir="ltr">REGION: {{.Report.Region}}</span>{{end}}
    </div>
    <div class="toolbar">
      <button class="btn" onclick="toggleTheme()" id="theme-btn" data-fa="تم روشن" data-en="Light Mode"></button>
      <button class="btn" onclick="toggleLang()" data-fa="English" data-en="فارسی"></button>
      <button class="btn" onclick="copyShare()" id="share-btn" data-fa="کپی خلاصه" data-en="Copy Summary"></button>
      <button class="btn" onclick="downloadJSON()" data-fa="دانلود JSON" data-en="Download JSON"></button>
      <button class="btn btn-accent" onclick="window.print()" data-fa="چاپ / PDF" data-en="Print / PDF"></button>
    </div>
  </div>

  <div class="hero-card {{.VerdictClass}}">
    <div class="hero-top">
      <div class="hero-main">
        <div class="brand-row" style="margin-bottom:4px;">
          <span class="badge badge-info mono">{{.Report.Summary.RootCauseVerdict}}</span>
          {{if .Report.Summary.DPIProfile}}<span class="badge badge-warn mono">DPI: {{.Report.Summary.DPIProfile}}</span>{{end}}
          <span class="badge mono">{{.Report.Summary.CensorshipSeverity}}</span>
        </div>
        <h1 class="hero-title">
          <span class="t-fa">{{.Report.Summary.HeadlineFA}}</span>
          <span class="t-en" style="display:none;">{{.Report.Summary.HeadlineEN}}</span>
        </h1>
        <div class="muted mono meta-ltr" dir="ltr">
          UTC: {{.Report.GeneratedAtUTC}} · Source: {{.Report.SourceIP}}{{if .Report.Interface}} ({{.Report.Interface}}){{end}} · Redact={{.Report.Redacted}} · Reality SNI: {{.BestRealitySNI}}
        </div>
      </div>
      <div class="ring-box">
        {{.ScoreRingSVG}}
        <div class="muted" style="font-weight:800;margin-top:2px;" data-fa="امتیاز سلامت خط" data-en="HEALTH SCORE"></div>
      </div>
    </div>
    <ul class="findings-list t-fa" dir="rtl">
      {{range .FindingsFAHTML}}<li>{{.}}</li>{{end}}
    </ul>
    <ul class="findings-list t-en" dir="ltr" style="display:none;">
      {{range .FindingsENHTML}}<li>{{.}}</li>{{end}}
    </ul>
  </div>

  <div class="layer-grid">
    {{range .LayerCards}}
    <div class="layer-card">
      <div class="layer-top">
        <span class="t-fa">{{.LabelFA}}</span>
        <span class="t-en" style="display:none;">{{.LabelEN}}</span>
        <span class="mono" style="color:{{.Color}};">{{.Score}}</span>
      </div>
      <div class="layer-bar"><div class="layer-fill" style="width:{{.Score}}%;background:{{.Color}};"></div></div>
    </div>
    {{end}}
  </div>

  <div class="grid-3">
    <div class="card" style="margin-bottom:0;">
      <div class="card-title">
        <span data-fa="لایه ۱: مودم / آنتن و گیت‌وی" data-en="Tier 1: Local Gateway"></span>
        {{if not .GatewayMeasured}}<span class="badge badge-info" dir="ltr" data-fa="اندازه‌گیری نشد" data-en="NOT MEASURED"></span>{{else if .Report.Speedtest.LocalGateway.OK}}<span class="badge badge-ok" dir="ltr">OK</span>{{else}}<span class="badge badge-bad" dir="ltr">ISSUE</span>{{end}}
      </div>
      {{if not .GatewayMeasured}}
      <div class="metric-big mono" dir="ltr">—</div>
      <div class="muted" style="margin-top:6px;"><span class="t-fa">گیت‌وی محلی توسط سیستم‌عامل گزارش نشد</span><span class="t-en" style="display:none;">Local router/gateway not exposed by OS</span></div>
      {{else}}
      <div class="metric-big mono" dir="ltr">{{printf "%.1f" .Report.Speedtest.LocalGateway.LossPct}}% loss</div>
      <div class="muted mono meta-ltr" dir="ltr" style="margin-top:6px;">
        {{.Report.Speedtest.LocalGateway.Target}} · p50={{printf "%.1f" .Report.Speedtest.LocalGateway.MedianMs}} ms · jitter={{printf "%.1f" .Report.Speedtest.LocalGateway.JitterMs}} ms
      </div>
      {{end}}
    </div>
    <div class="card" style="margin-bottom:0;">
      <div class="card-title">
        <span data-fa="لایه ۲: شبکه داخلی ({{.DomesticLabelFA}})" data-en="Tier 2: Domestic ({{.DomesticLabelEN}})"></span>
        {{if .Report.Summary.AccessBackboneDegraded}}<span class="badge badge-warn" dir="ltr">DEGRADED</span>{{else if .Report.Speedtest.DomesticTier.OK}}<span class="badge badge-ok" dir="ltr">OK</span>{{else}}<span class="badge badge-bad" dir="ltr">DROP</span>{{end}}
      </div>
      <div class="metric-big mono" dir="ltr" style="color:var(--cyan);">{{printf "%.1f" .Report.Speedtest.DomesticTier.MedianMs}} ms</div>
      <div class="muted mono meta-ltr" dir="ltr" style="margin-top:6px;">
        loss={{printf "%.1f" .Report.Speedtest.DomesticTier.LossPct}}% · jitter={{printf "%.1f" .Report.Speedtest.DomesticTier.JitterMs}} ms · {{.Report.Speedtest.Domestic.Host}}
      </div>
    </div>
    <div class="card" style="margin-bottom:0;">
      <div class="card-title">
        <span data-fa="لایه ۳: بین‌الملل، IPv6 و WS" data-en="Tier 3: Foreign, IPv6 &amp; WS"></span>
        {{if .Report.Speedtest.ForeignTier.OK}}<span class="badge badge-ok" dir="ltr">REACHABLE</span>{{else}}<span class="badge badge-bad" dir="ltr">BLOCKED</span>{{end}}
      </div>
      <div class="metric-big mono" dir="ltr" style="color:var(--coral);">{{printf "%.1f" .Report.Speedtest.ForeignTier.MedianMs}} ms</div>
      <div class="pill-row" style="margin-top:8px;">
        <span class="badge {{if .IPv6OK}}badge-ok{{else}}badge-warn{{end}} mono" dir="ltr">IPv6: {{.IPv6StatusLabel}}</span>
        <span class="badge {{if .WSOK}}badge-ok{{else}}badge-bad{{end}} mono" dir="ltr">WS: {{.WSStatusLabel}}</span>
        <span class="badge {{if .Report.Summary.QUICBlocked}}badge-bad{{else}}badge-ok{{end}} mono" dir="ltr">QUIC: {{if .Report.Summary.QUICBlocked}}DROP{{else}}OK{{end}}</span>
      </div>
    </div>
  </div>

  <div class="card">
    <div class="card-title">
      <span data-fa="مقایسه اسپیدتست داخل کشور در برابر بین‌الملل" data-en="Domestic vs International Speedtest Comparison"></span>
      <span class="badge badge-info mono">RATIO {{printf "%.2f" .Report.Speedtest.DownloadRatio}}x</span>
    </div>
    <div class="grid-2" style="margin-bottom:12px;">
      <div class="spd-box-ir">
        <div style="font-weight:900;color:var(--cyan);" data-fa="سرعت داخل کشور ({{.DomesticLabelFA}})" data-en="Domestic Speed ({{.DomesticLabelEN}})"></div>
        <div class="metric-big" style="margin:6px 0;color:var(--cyan);">
          <bdi dir="ltr" class="speed-val">{{printf "%.2f" .Report.Speedtest.Domestic.DownloadMbps}} Mbps ↓</bdi>{{if .Report.Speedtest.Domestic.UploadSupported}} · <bdi dir="ltr" class="speed-val">{{printf "%.2f" .Report.Speedtest.Domestic.UploadMbps}} Mbps ↑</bdi>{{end}}
        </div>
        <div class="muted mono meta-ltr" dir="ltr">
          Provider: {{.Report.Speedtest.Domestic.Provider}} ({{.Report.Speedtest.Domestic.TargetIP}})<br>
          {{if gt .Report.Speedtest.Domestic.SingleStreamMbps 0.0}}1-Conn: {{printf "%.2f" .Report.Speedtest.Domestic.SingleStreamMbps}} Mbps · {{.Report.Speedtest.Domestic.MultiStreamCount}}-Conn: {{printf "%.2f" .Report.Speedtest.Domestic.MultiStreamMbps}} Mbps<br>{{end}}
          TTFB: {{printf "%.0f" .Report.Speedtest.Domestic.TTFBMs}} ms · Bytes: {{.Report.Speedtest.Domestic.BytesDown}} · Latency: {{printf "%.1f" .Report.Speedtest.DomesticTier.MedianMs}} ms
        </div>
      </div>
      <div class="spd-box-ext">
        <div style="font-weight:900;color:var(--coral);" data-fa="سرعت خارج از کشور (بین‌الملل)" data-en="International Speed (Global)"></div>
        <div class="metric-big" style="margin:6px 0;color:var(--coral);">
          <bdi dir="ltr" class="speed-val">{{printf "%.2f" .Report.Speedtest.International.DownloadMbps}} Mbps ↓</bdi>{{if .Report.Speedtest.International.UploadSupported}} · <bdi dir="ltr" class="speed-val">{{printf "%.2f" .Report.Speedtest.International.UploadMbps}} Mbps ↑</bdi>{{end}}
        </div>
        <div class="muted mono meta-ltr" dir="ltr">
          Provider: {{.Report.Speedtest.International.Provider}} ({{.Report.Speedtest.International.TargetIP}})<br>
          {{if gt .Report.Speedtest.International.SingleStreamMbps 0.0}}1-Conn: {{printf "%.2f" .Report.Speedtest.International.SingleStreamMbps}} Mbps · {{.Report.Speedtest.International.MultiStreamCount}}-Conn: {{printf "%.2f" .Report.Speedtest.International.MultiStreamMbps}} Mbps<br>{{end}}
          TTFB: {{printf "%.0f" .Report.Speedtest.International.TTFBMs}} ms · Latency Diff: {{.SignedLatencyDiff}} · Gap: {{printf "%.1f" .Report.Speedtest.BandwidthGapPct}}%
        </div>
      </div>
    </div>
    <div>
      {{.SpeedSVG}}
      <div class="legend">
        <span><span class="dot" style="background:#22D3EE;"></span><span data-fa="سرعت لحظه‌ای داخل کشور ({{.IRSamplesN}} نمونه)" data-en="Domestic Curve ({{.IRSamplesN}} samples)"></span></span>
        <span><span class="dot" style="background:#F43F5E;"></span><span data-fa="سرعت لحظه‌ای بین‌الملل ({{.EXTSamplesN}} نمونه)" data-en="International Curve ({{.EXTSamplesN}} samples)"></span></span>
      </div>
    </div>
  </div>

  {{if or .HasEvasionCards .HasRealitySNIs}}
  <div class="card">
    <div class="card-title">
      <span data-fa="ماتریس بصری بایپس DPI و استخر SNI سالم Reality" data-en="Visual DPI Evasion Matrix &amp; Reality SNI Pool"></span>
      <span class="badge badge-ok mono">BEST: {{.Report.Summary.BestEvasionMethod}}</span>
    </div>
    {{if .HasEvasionCards}}
    <div class="evasion-grid" dir="ltr">
      {{range .EvasionCards}}
      <div class="ev-card {{.StateCls}}" dir="ltr">
        <div class="ev-head">
          <span class="ev-name mono">{{.Label}}</span>
          <span class="badge mono">{{.Badge}}</span>
        </div>
        <div class="ev-meta mono">TCP {{.TCPMs}}ms · TLS {{.TLSMs}}ms</div>
        <div class="ev-meta mono" style="font-size:9.8px;word-break:break-word;">{{.Outcome}}</div>
      </div>
      {{end}}
    </div>
    {{end}}
    {{if .HasRealitySNIs}}
    <div style="font-size:12.5px;font-weight:800;margin-top:14px;color:var(--muted);" data-fa="بهترین دامنه‌های TLS 1.3 + H2 برای VLESS Reality روی همین خط:" data-en="Tested TLS 1.3 + h2 Reality SNI Candidates on This Path:"></div>
    <div class="sni-strip" dir="ltr">
      {{range $i, $s := .RealitySNIs}}
      <div class="sni-card {{if and (eq $i 0) $s.OK}}sni-best{{end}}" dir="ltr">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:4px;">
          <span class="mono" style="font-size:12px;font-weight:800;">{{$s.SNI}}</span>
          {{if and (eq $i 0) $s.OK}}<span class="badge badge-info mono">BEST</span>{{else if $s.OK}}<span class="badge badge-ok mono">OK</span>{{else}}<span class="badge badge-bad mono">FAIL</span>{{end}}
        </div>
        <div class="muted mono" style="font-size:10.5px;margin-top:4px;">{{$s.IP}} · {{printf "%.0f" $s.RTTMs}}ms · TLS1.3={{$s.TLS13}} · h2={{$s.H2}}</div>
      </div>
      {{end}}
    </div>
    {{end}}
  </div>
  {{end}}

  <div class="playbook-card">
    <div class="card-title" style="border-bottom-color:var(--ok-bd);">
      <span style="color:var(--ok-fg);" data-fa="راهنمای عملی دورزدن و کانفیگ آماده کپی (Hiddify / Xray)" data-en="Actionable Playbook &amp; 1-Click Client Snippets"></span>
      <span class="badge badge-ok mono">{{.Report.Summary.RecommendedFragment}}</span>
    </div>
    <div class="pill-row">
      {{range .Report.Summary.RecommendedProtocols}}<span class="badge badge-info mono">{{.}}</span>{{end}}
      {{range .Report.Summary.DPIFingerprint}}<span class="badge badge-warn mono">{{.}}</span>{{end}}
    </div>
    <ol class="playbook-list t-fa" dir="rtl">
      {{range .PlaybookFAHTML}}<li>{{.}}</li>{{end}}
    </ol>
    <ol class="playbook-list t-en" dir="ltr" style="display:none;">
      {{range .PlaybookENHTML}}<li>{{.}}</li>{{end}}
    </ol>
    <div class="tab-bar">
      <div class="tabs">
        <button class="btn btn-active" onclick="showTab('hiddify', this)">Hiddify Config JSON</button>
        <button class="btn" onclick="showTab('xray', this)">Xray / V2RayN JSON</button>
        <button class="btn" onclick="showTab('summary', this)" data-fa="خلاصه اشتراک‌گذاری (بدون IP)" data-en="Share Summary (IP-Free)"></button>
      </div>
      <button class="btn btn-accent" onclick="copyActiveSnippet()" id="copy-snippet-btn" data-fa="کپی این تنظیم" data-en="Copy Snippet"></button>
    </div>
    <pre class="code-box mono" id="snip-hiddify">{{.HiddifyJSON}}</pre>
    <pre class="code-box mono" id="snip-xray" style="display:none;">{{.XrayJSON}}</pre>
    <pre class="code-box" id="snip-summary" style="display:none;"></pre>
  </div>

  <div class="filter-bar">
    <div class="tabs">
      <button class="btn btn-active" onclick="setRowFilter('all', this)" data-fa="همه نتایج" data-en="All Rows"></button>
      <button class="btn" onclick="setRowFilter('bad', this)" data-fa="فقط اختلال / مسدود" data-en="Issues Only"></button>
      <button class="btn" onclick="setRowFilter('ok', this)" data-fa="فقط سالم" data-en="OK Only"></button>
    </div>
    <input type="search" class="search-input" id="row-search" oninput="applyTableFilters()" placeholder="Search probe / IP / outcome...">
  </div>

  <div class="grid-2">
    <details class="card" open style="margin-bottom:0;">
      <summary><span data-fa="۱. دستکاری DNS (پورت‌های 53، 5353 و HTTPS RR)" data-en="1. DNS Hijacking &amp; HTTPS RR Stripping"></span></summary>
      <div class="tbl-wrap">
        <table class="filterable">
          <thead><tr><th data-fa="تست" data-en="Probe"></th><th data-fa="سرور" data-en="Resolver"></th><th data-fa="تأخیر" data-en="RTT"></th><th data-fa="نتیجه" data-en="Verdict"></th></tr></thead>
          <tbody>
          {{range .DNSRows}}
          <tr data-ok="{{.OKFlag}}"><td class="mono td-ltr" dir="ltr">{{.Key}}</td><td class="mono td-ltr" dir="ltr">{{.ValA}}</td><td class="mono td-num" dir="ltr">{{.ValB}}</td><td><span class="badge {{if .OK}}badge-ok{{else}}badge-bad{{end}} mono" dir="ltr">{{.Status}}</span></td></tr>
          {{end}}
          </tbody>
        </table>
      </div>
    </details>

    <details class="card" open style="margin-bottom:0;">
      <summary><span data-fa="۲. پورت‌ها، DoT، DoQ، QUIC، IPv6 و WebSocket" data-en="2. Ports, Encrypted DNS, QUIC, IPv6 &amp; WS"></span></summary>
      <div class="tbl-wrap">
        <table class="filterable">
          <thead><tr><th data-fa="پروتکل" data-en="Protocol"></th><th data-fa="مسیر" data-en="Endpoint"></th><th data-fa="زمان" data-en="Metrics"></th><th data-fa="وضعیت" data-en="Status"></th></tr></thead>
          <tbody>
          {{range .ProtoRows}}
          <tr data-ok="{{.OKFlag}}"><td class="mono td-ltr" dir="ltr">{{.Key}}</td><td class="mono td-ltr" dir="ltr">{{.ValA}}</td><td class="mono td-num" dir="ltr">{{.ValB}}</td><td><span class="badge {{if .OK}}badge-ok{{else}}badge-bad{{end}} mono" dir="ltr">{{.Status}}</span></td></tr>
          {{end}}
          </tbody>
        </table>
      </div>
    </details>
  </div>

  <div class="grid-2" style="margin-top:14px;">
    <details class="card" open style="margin-bottom:0;">
      <summary><span data-fa="۳. جزئیات تست‌های DPI و بایپس‌های TLS" data-en="3. Synthetic SNI DPI &amp; TLS Split Matrix"></span></summary>
      <div class="tbl-wrap">
        <table class="filterable">
          <thead><tr><th data-fa="آزمون" data-en="Check"></th><th data-fa="TCP" data-en="TCP"></th><th data-fa="TLS" data-en="TLS"></th><th data-fa="خروجی" data-en="Outcome"></th></tr></thead>
          <tbody>
          {{range .DPIRows}}
          <tr data-ok="{{.OKFlag}}"><td class="mono td-ltr" dir="ltr">{{.Key}}</td><td class="mono td-ltr" dir="ltr">{{.ValA}}</td><td class="mono td-num" dir="ltr">{{.ValB}}</td><td><span class="badge {{if .OK}}badge-ok{{else}}badge-bad{{end}} mono" dir="ltr">{{.Status}}</span></td></tr>
          {{end}}
          </tbody>
        </table>
      </div>
    </details>

    <details class="card" open style="margin-bottom:0;">
      <summary><span data-fa="۴. دانلود Fastly (512KB) و سرورهای ابری" data-en="4. Fastly POPs (512KB) &amp; Cloud Reachability"></span></summary>
      <div class="tbl-wrap">
        <table class="filterable">
          <thead><tr><th data-fa="نود" data-en="Node"></th><th data-fa="حجم" data-en="Bytes"></th><th data-fa="سرعت" data-en="Speed"></th><th data-fa="وضعیت" data-en="Stage"></th></tr></thead>
          <tbody>
          {{range .FastlyRows}}
          <tr data-ok="{{.OKFlag}}"><td class="mono td-ltr" dir="ltr">{{.Key}}</td><td class="mono td-num" dir="ltr">{{.ValA}}</td><td class="mono td-num" dir="ltr">{{.ValB}}</td><td><span class="badge {{if .OK}}badge-ok{{else}}badge-bad{{end}} mono" dir="ltr">{{.Status}}</span></td></tr>
          {{end}}
          </tbody>
        </table>
        {{if .HasCloud}}
        <div style="font-size:13px;font-weight:900;margin:12px 0 6px 0;" data-fa="سرورهای ابری (Cloud / VPS)" data-en="Cloud &amp; VPS Reachability"></div>
        <table class="filterable">
          <thead><tr><th data-fa="ارائه‌دهنده" data-en="Provider"></th><th data-fa="پورت" data-en="Port"></th><th data-fa="تأخیر" data-en="RTT"></th><th data-fa="وضعیت" data-en="Status"></th></tr></thead>
          <tbody>
          {{range .CloudRows}}
          <tr data-ok="{{.OKFlag}}"><td class="mono td-ltr" dir="ltr">{{.Key}}</td><td class="mono td-ltr" dir="ltr">{{.ValA}}</td><td class="mono td-num" dir="ltr">{{.ValB}}</td><td><span class="badge {{if .OK}}badge-ok{{else}}badge-bad{{end}} mono" dir="ltr">{{.Status}}</span></td></tr>
          {{end}}
          </tbody>
        </table>
        {{end}}
      </div>
    </details>
  </div>

  <div class="footer">
    <div dir="ltr" class="meta-ltr">Powered by <b>{{.Report.App}} v{{.Report.Version}}</b> — Created by <b>{{.Report.Author}} ({{.Report.Brand}})</b> · <a href="{{.Report.RepoURL}}">{{.Report.RepoURL}}</a></div>
    <div class="mono meta-ltr" dir="ltr">SHA-256: {{.Report.SHA256Digest}}</div>
  </div>
</div>

<textarea id="raw-json" style="display:none;">{{.RawJSON}}</textarea>
<textarea id="share-fa" style="display:none;">{{.ShareSummaryFA}}</textarea>
<textarea id="share-en" style="display:none;">{{.ShareSummaryEN}}</textarea>
<script>
let curLang = "{{.InitialLang}}";
let curTheme = "dark";
let curTab = "hiddify";
let curFilter = "all";

function updateThemeButton() {
  const b = document.getElementById("theme-btn");
  if (!b) return;
  if (curTheme === "dark") {
    b.textContent = curLang === "fa" ? "تم روشن" : "Light Mode";
  } else {
    b.textContent = curLang === "fa" ? "تم تیره" : "Dark Mode";
  }
}

function updateSummaryBox() {
  const box = document.getElementById("snip-summary");
  const src = document.getElementById(curLang === "fa" ? "share-fa" : "share-en");
  if (box && src) {
    box.textContent = src.value;
    box.style.direction = curLang === "fa" ? "rtl" : "ltr";
    box.style.textAlign = curLang === "fa" ? "right" : "left";
    box.style.unicodeBidi = "plaintext";
  }
}

function applyLang(lang) {
  curLang = lang === "en" ? "en" : "fa";
  const root = document.getElementById("doc-root");
  root.lang = curLang;
  root.dir = curLang === "fa" ? "rtl" : "ltr";
  document.querySelectorAll("[data-fa]").forEach(el => {
    if (el.id === "theme-btn") return;
    el.textContent = el.getAttribute("data-" + curLang);
  });
  document.querySelectorAll(".t-fa").forEach(el => {
    el.style.display = curLang === "fa" ? "" : "none";
  });
  document.querySelectorAll(".t-en").forEach(el => {
    el.style.display = curLang === "en" ? "" : "none";
  });
  const search = document.getElementById("row-search");
  if (search) {
    search.placeholder = curLang === "fa" ? "جستجو در نام تست، IP یا وضعیت..." : "Search probe / IP / outcome...";
  }
  updateThemeButton();
  updateSummaryBox();
}

function toggleLang() {
  applyLang(curLang === "fa" ? "en" : "fa");
}

function toggleTheme() {
  curTheme = curTheme === "dark" ? "light" : "dark";
  document.getElementById("doc-root").setAttribute("data-theme", curTheme);
  updateThemeButton();
}

function showTab(name, btn) {
  curTab = name;
  ["hiddify", "xray", "summary"].forEach(k => {
    const el = document.getElementById("snip-" + k);
    if (el) el.style.display = k === name ? "" : "none";
  });
  if (btn && btn.parentElement) {
    btn.parentElement.querySelectorAll(".btn").forEach(x => x.classList.remove("btn-active"));
    btn.classList.add("btn-active");
  }
}

function copyText(txt, btnId) {
  const done = () => {
    const b = document.getElementById(btnId);
    if (!b) return;
    const old = b.textContent;
    b.textContent = curLang === "fa" ? "کپی شد!" : "Copied!";
    setTimeout(() => { b.textContent = old; }, 1400);
  };
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(txt).then(done).catch(() => {});
  } else {
    const ta = document.createElement("textarea");
    ta.value = txt;
    document.body.appendChild(ta);
    ta.select();
    try { document.execCommand("copy"); done(); } catch (e) {}
    document.body.removeChild(ta);
  }
}

function copyActiveSnippet() {
  const el = document.getElementById("snip-" + curTab);
  if (el) copyText(el.textContent, "copy-snippet-btn");
}

function copyShare() {
  const src = document.getElementById(curLang === "fa" ? "share-fa" : "share-en");
  if (src) copyText(src.value, "share-btn");
}

function downloadJSON() {
  const txt = document.getElementById("raw-json").value;
  const blob = new Blob([txt], { type: "application/json;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = "filternet-{{.Report.ReportID}}.json";
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function setRowFilter(mode, btn) {
  curFilter = mode;
  if (btn && btn.parentElement) {
    btn.parentElement.querySelectorAll(".btn").forEach(x => x.classList.remove("btn-active"));
    btn.classList.add("btn-active");
  }
  applyTableFilters();
}

function applyTableFilters() {
  const qEl = document.getElementById("row-search");
  const q = qEl ? qEl.value.trim().toLowerCase() : "";
  document.querySelectorAll("table.filterable tbody tr").forEach(tr => {
    const ok = tr.getAttribute("data-ok") === "1";
    const matchMode = curFilter === "all" || (curFilter === "ok" && ok) || (curFilter === "bad" && !ok);
    const matchQuery = !q || tr.textContent.toLowerCase().indexOf(q) !== -1;
    tr.style.display = matchMode && matchQuery ? "" : "none";
  });
}

applyLang(curLang);
</script>
</body>
</html>
`
