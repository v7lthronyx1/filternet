package filternet

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type PathReport struct {
	Tunnel         bool           `json:"tunnel"`
	TCPControlLoss float64        `json:"tcp_control_loss_pct"`
	Providers      []ProviderPath `json:"providers,omitempty"`
	UDP            []UDPHealth    `json:"udp,omitempty"`
	Quota          *QuotaReport   `json:"quota,omitempty"`
}

func RunPathChecks(ctx context.Context, pn *ProbeNet, quick bool) *PathReport {
	pctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	rep := &PathReport{}
	var wg sync.WaitGroup
	wg.Add(4)
	go func() { defer wg.Done(); rep.Tunnel = DetectTunnel(pctx, pn) }()
	go func() { defer wg.Done(); rep.UDP = runUDPHealth(pctx, pn, udpTargets) }()
	go func() {
		defer wg.Done()
		rep.TCPControlLoss = MeasureTCPBurst(pctx, pn, "control", "104.16.132.229", 443, 8, 2500*time.Millisecond, false).LossPct
	}()
	go func() { defer wg.Done(); rep.Quota = RunQuotaChecks(pctx, pn, quick) }()
	var ips []string
	if !quick {
		wg.Add(1)
		go func() { defer wg.Done(); ips = resolveProviders(pctx, pn, providerTargets) }()
	}
	wg.Wait()
	if !quick {
		rep.Providers = runProviderPaths(pctx, pn, providerTargets, ips, 4*time.Second)
	}
	return rep
}

func applyPathReport(sum *DiagnosisSummary, p *PathReport) {
	if p == nil {
		return
	}
	sum.TunnelInPath = p.Tunnel
	if p.Tunnel {
		return
	}
	cdnOpen, hostingGrey := 0, []string{}
	for _, x := range p.Providers {
		switch x.Status {
		case PathOpen:
			sum.OpenProviders = append(sum.OpenProviders, x.Provider)
			if x.Class == ClassCDN {
				cdnOpen++
			}
		case PathFlowCutoff:
			sum.FlowCutoffProviders = append(sum.FlowCutoffProviders, x.Provider)
			if x.StoppedPackets > sum.FlowCutoffPackets {
				sum.FlowCutoffPackets = x.StoppedPackets
			}
			if sum.FlowCutoffMinPackets == 0 || x.StoppedPackets < sum.FlowCutoffMinPackets {
				sum.FlowCutoffMinPackets = x.StoppedPackets
			}
		case PathFlowSlowed:
			sum.FlowSlowedProviders = append(sum.FlowSlowedProviders, x.Provider)
		case PathIPGreylisted, PathIPBlocked:
			if x.Class == ClassHosting {
				hostingGrey = append(hostingGrey, x.Provider)
			}
		}
	}
	if cdnOpen >= 2 && len(hostingGrey) >= 2 {
		sum.GreylistedProviders = hostingGrey
	}

	lossy, cut, small := 0, 0, 0
	for _, u := range p.UDP {
		if u.Kind != UDPKindSmall || u.Sent == 0 {
			continue
		}
		small++
		if patternStopsMidway(u.Pattern) {
			cut++
		} else if u.LossPct >= 25 {
			lossy++
		}
	}
	if small >= 2 && p.TCPControlLoss <= 13 {
		sum.UDPFlowCutoff = cut == small
		sum.UDPSelectiveLoss = !sum.UDPFlowCutoff && lossy+cut == small
	}
	if p.Quota != nil {
		sum.PostHandshakeQuotaDetected = p.Quota.PostHandshakeQuota
		sum.QuotaCliffBytes = p.Quota.QuotaCliffBytes
		sum.ASNBoundSNIWhitelist = p.Quota.ASNBoundWhitelist || p.Quota.SameIPSNIWhitelist
		sum.ECHOuterSNIBlocked = p.Quota.ECHOuterSNIBlocked
		sum.SameIPBlockedSNIs = append([]string(nil), p.Quota.SameIPBlockedSNIs...)
	}
}

func pathFingerprints(sum *DiagnosisSummary) []string {
	var out []string
	add := func(on bool, name string) {
		if on {
			out = append(out, name)
		}
	}
	add(sum.TunnelInPath, "TUNNEL_IN_PATH")
	add(len(sum.FlowCutoffProviders) > 0, "FLOW_CUTOFF_EARLY")
	add(len(sum.FlowSlowedProviders) > 0, "FLOW_SLOWED_EARLY")
	add(len(sum.GreylistedProviders) > 0, "HOSTING_IP_GREYLIST")
	add(sum.UDPSelectiveLoss, "UDP_SELECTIVE_LOSS")
	add(sum.UDPFlowCutoff, "UDP_FLOW_CUTOFF")
	add(sum.PostHandshakeQuotaDetected, "POST_HANDSHAKE_TCP_QUOTA")
	add(sum.ASNBoundSNIWhitelist, "ASN_BOUND_SNI_WHITELIST")
	add(sum.ECHOuterSNIBlocked, "CLOUDFLARE_ECH_BLOCKED")
	return out
}

func pathPenalty(sum *DiagnosisSummary) int {
	n := 0
	if len(sum.FlowCutoffProviders) > 0 {
		n += 12
	} else if len(sum.FlowSlowedProviders) > 0 {
		n += 6
	}
	if len(sum.GreylistedProviders) > 0 {
		n += 8
	}
	if sum.UDPSelectiveLoss || sum.UDPFlowCutoff {
		n += 8
	}
	if sum.PostHandshakeQuotaDetected {
		n += 18
	}
	if sum.ASNBoundSNIWhitelist {
		n += 10
	}
	if sum.ECHOuterSNIBlocked {
		n += 6
	}
	return n
}

func (sum *DiagnosisSummary) addFinding(en, fa string) {
	sum.FindingsEN = append(sum.FindingsEN, en)
	sum.FindingsFA = append(sum.FindingsFA, fa)
}

func addTunnelFinding(sum *DiagnosisSummary) {
	if !sum.TunnelInPath {
		return
	}
	sum.addFinding(
		"A VPN, proxy or middlebox answers in place of the real servers, so this scan describes that path and not your ISP. Turn it off, or pick your Wi-Fi or Ethernet interface in the scan options, and scan again.",
		"یک VPN، پروکسی یا واسط به‌جای سرورهای واقعی جواب می‌دهد؛ پس این اسکن وضعیت همان مسیر را نشان می‌دهد، نه اپراتور را. آن را خاموش کنید یا در تنظیمات اسکن کارت Wi-Fi یا LAN را انتخاب کنید و دوباره اسکن کنید.",
	)
}

func addPathFindings(sum *DiagnosisSummary, p *PathReport) {
	if p == nil || sum.TunnelInPath {
		return
	}
	open := strings.Join(sum.OpenProviders, ", ")
	if len(sum.FlowCutoffProviders) > 0 {
		names := strings.Join(sum.FlowCutoffProviders, ", ")
		after, afterFA := fmt.Sprint(sum.FlowCutoffPackets), fmt.Sprint(sum.FlowCutoffPackets)
		if sum.FlowCutoffMinPackets < sum.FlowCutoffPackets {
			after = fmt.Sprintf("%d to %d", sum.FlowCutoffMinPackets, sum.FlowCutoffPackets)
			afterFA = fmt.Sprintf("%d تا %d", sum.FlowCutoffMinPackets, sum.FlowCutoffPackets)
		}
		sum.addFinding(
			fmt.Sprintf("Early cutoff: connections to %s start normally and then stop after about %s packets, twice in a row, while a 1 KB request to the same server completes. Full downloads: %s.", names, after, nonEmpty(open, "none")),
			fmt.Sprintf("قطع زودهنگام: اتصال به %s عادی شروع می‌شود و هر دو بار بعد از حدود %s بسته می‌ایستد، در حالی که درخواست 1 KB به همان سرور کامل می‌رسد. دانلود کامل: %s.", names, afterFA, nonEmpty(open, "هیچ‌کدام")),
		)
	}
	if len(sum.FlowSlowedProviders) > 0 {
		names := strings.Join(sum.FlowSlowedProviders, ", ")
		sum.addFinding(
			fmt.Sprintf("Early slowdown: after the first 16 KB, connections to %s drop below %.0f KB/s while other providers stay at least five times faster.", names, flowSlowKBps),
			fmt.Sprintf("کند شدن زودهنگام: بعد از 16 KB اول، سرعت اتصال به %s به کمتر از %.0f KB/s می‌رسد، در حالی که سرویس‌دهنده‌های دیگر دست‌کم پنج برابر سریع‌ترند.", names, flowSlowKBps),
		)
	}
	if len(sum.GreylistedProviders) > 0 {
		names := strings.Join(sum.GreylistedProviders, ", ")
		sum.addFinding(
			fmt.Sprintf("Restricted server addresses: %s do not answer under any site name, while large CDNs work. Working providers: %s.", names, nonEmpty(open, "none")),
			fmt.Sprintf("محدود شدن آی‌پی سرورها: %s با هیچ نام سایتی جواب نمی‌دهند، در حالی که CDNهای بزرگ کار می‌کنند. سرویس‌دهنده‌های سالم: %s.", names, nonEmpty(open, "هیچ‌کدام")),
		)
	}
	if sum.UDPFlowCutoff {
		sum.addFinding(
			"UDP cutoff: small UDP packets are answered at first and then the same connection goes silent, on two separate networks, while TCP has no loss.",
			"قطع UDP: بسته‌های کوچک UDP اول جواب می‌گیرند و بعد همان اتصال بی‌پاسخ می‌شود. این روی دو شبکه‌ی جدا دیده شد، در حالی که TCP افت ندارد.",
		)
	}
	if sum.UDPSelectiveLoss {
		worst := 0.0
		for _, u := range p.UDP {
			if u.Kind == UDPKindSmall && u.LossPct > worst {
				worst = u.LossPct
			}
		}
		sum.addFinding(
			fmt.Sprintf("Selective UDP loss: up to %.0f%% of small UDP packets are lost on two separate networks, while TCP loss is %.0f%%.", worst, p.TCPControlLoss),
			fmt.Sprintf("افت عمدی UDP: تا %.0f%% بسته‌های کوچک UDP روی دو شبکه‌ی جدا گم می‌شوند، در حالی که افت TCP برابر %.0f%% است.", worst, p.TCPControlLoss),
		)
	}
	if sum.PostHandshakeQuotaDetected {
		cliff := sum.QuotaCliffBytes
		if cliff <= 0 {
			cliff = 1400
		}
		targets := "direct hosting"
		if p.Quota != nil && len(p.Quota.QuotaTargets) > 0 {
			targets = strings.Join(p.Quota.QuotaTargets, ", ")
		}
		sum.addFinding(
			fmt.Sprintf("Post-handshake TCP byte-quota cliff detected on %s: small TLS requests complete cleanly, then payloads above ~%d bytes freeze silently.", targets, cliff),
			fmt.Sprintf("قفل سقف بایت پس از دست‌دادن TCP روی %s شناسایی شد: درخواست‌های کوچک TLS سالم عبور می‌کنند ولی ارسال بالای حدود %d بایت بی‌صدا قفل می‌شود.", targets, cliff),
		)
	}
	if sum.ASNBoundSNIWhitelist {
		blocked := strings.Join(sum.SameIPBlockedSNIs, ", ")
		if blocked == "" {
			blocked = "non-matching SNIs"
		}
		sum.addFinding(
			fmt.Sprintf("Same-IP / ASN-bound SNI whitelist confirmed: control CDN domains work while %s are blocked on the exact same IP or spoofed ASN.", blocked),
			fmt.Sprintf("وایت‌لیست SNI مقید به ASN یا آی‌پی یکسان تایید شد: دامنه‌های مجاز کار می‌کنند ولی %s روی همان آی‌پی یا ASN جعلی مسدود می‌شوند.", blocked),
		)
	}
	if sum.ECHOuterSNIBlocked {
		sum.addFinding(
			"Cloudflare ECH outer SNI (cloudflare-ech.com) is blocked on the same Anycast IP where standard CDN SNIs succeed.",
			"دامنه ECH کلودفلر (cloudflare-ech.com) روی همان آی‌پی Anycast که CDN عادی باز است مسدود شده است.",
		)
	}
}

func addPathPlaybook(sum *DiagnosisSummary) {
	add := func(en, fa string) {
		sum.AggressivePlaybookEN = append(sum.AggressivePlaybookEN, en)
		sum.AggressivePlaybookFA = append(sum.AggressivePlaybookFA, fa)
	}
	if len(sum.FlowCutoffProviders) > 0 {
		add("Early cutoff: put the server behind a CDN, or use XHTTP in packet-up mode so that each request stays short. Turn Mux off, because it puts all traffic on the one connection that gets cut.",
			"قطع زودهنگام: سرور را پشت CDN ببرید یا از XHTTP در حالت packet-up استفاده کنید تا هر درخواست کوتاه بماند. Mux را خاموش کنید، چون همه‌ی ترافیک را روی همان اتصالی می‌برد که قطع می‌شود.")
	}
	if sum.PostHandshakeQuotaDetected {
		add("Post-handshake TCP quota (~1.2-1.4 KB): turn Mux OFF, switch direct clients to native dual-stack IPv6 with XHTTP packet-up, use WireGuard over ICMP (udp2raw) for relay-to-exit transit, and set net.ipv4.tcp_mtu_probing=0 on Linux servers to stop MSS collapsing to 48 bytes.",
			"سقف بایت TCP (~1.2 تا 1.4 KB): Mux را خاموش کنید، کلاینت مستقیم را روی IPv6 بومی با XHTTP packet-up بگذارید، برای پل ریلی از WireGuard روی ICMP (udp2raw) استفاده کنید و در سرورهای لینوکس net.ipv4.tcp_mtu_probing=0 بگذارید تا MSS به ۴۸ بایت سقوط نکند.")
	}
	if sum.ASNBoundSNIWhitelist || sum.ECHOuterSNIBlocked {
		add("ASN-bound SNI whitelist / ECH block: do not rely on cloudflare-ech.com, workers.dev, pages.dev, or spoofed big-tech SNIs on unrelated VPS ASNs.",
			"وایت‌لیست SNI مقید به ASN و مسدودیت ECH: روی cloudflare-ech.com، workers.dev، pages.dev یا جعل SNI سایت‌های بزرگ روی VPS متفرقه حساب نکنید.")
	}
	if len(sum.GreylistedProviders) > 0 {
		names := strings.Join(sum.GreylistedProviders, ", ")
		add(fmt.Sprintf("Restricted addresses: a new server at %s will not work directly on this line. Use a CDN in front of it or pick a provider that passed.", names),
			fmt.Sprintf("آی‌پی محدودشده: سرور تازه روی %s از این خط مستقیم کار نمی‌کند. جلوی آن CDN بگذارید یا سرویس‌دهنده‌ای انتخاب کنید که رد شده است.", names))
	}
	if sum.UDPSelectiveLoss || sum.UDPFlowCutoff {
		add("UDP is disrupted here: Hysteria2, TUIC and WireGuard will drop out. Stay on TCP.",
			"UDP روی این خط مختل است: Hysteria2 و TUIC و WireGuard قطع و وصل می‌شوند. روی TCP بمانید.")
	}
}
