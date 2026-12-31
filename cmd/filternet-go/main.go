package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/paneltune"
	"github.com/v7lthronyx1/filternet/pkg/studio"
)

func runGUISubcmd(args []string) {
	fs := flag.NewFlagSet("gui", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:0", "Loopback bind address")
	lang := fs.String("lang", "", "UI language, fa or en (default: the last one used)")
	noLaunch := fs.Bool("no-launch", false, "Do not auto-launch browser app window")
	loadReport := fs.String("load-report", "", "Optional FilterNet JSON report to preload")
	_ = fs.Parse(args)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := studio.Run(ctx, studio.Options{
		Addr:           *addr,
		Lang:           *lang,
		NoLaunch:       *noLaunch,
		LoadReportPath: *loadReport,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "FilterNet Studio Error: %v\n", err)
		os.Exit(1)
	}
}

func runTuneSubcmd(args []string) {
	fs := flag.NewFlagSet("tune", flag.ExitOnError)
	fromReport := fs.String("from-report", "", "Path to FilterNet JSON report")
	preset := fs.String("preset", "", "Operator preset (mci-loss-2026, irancell-antifrag-2026, tci-http302-2026)")
	panel := fs.String("panel", "", "Target panel (3x-ui, marzban, marzneshin, pasarguard, hiddify)")
	panelURL := fs.String("url", "", "Panel base URL")
	user := fs.String("user", "", "Panel admin username")
	pass := fs.String("pass", "", "Panel admin password")
	token := fs.String("token", "", "Panel API key / bearer token / session cookie")
	backend := fs.String("backend", "", "Marzneshin backend name (optional)")
	twoFA := fs.String("2fa", "", "3x-ui 2FA code (optional)")
	insecure := fs.Bool("insecure", false, "Skip TLS certificate verification")
	rebind443 := fs.Bool("rebind-443", false, "Rebind first Reality inbound to port 443 when alt ports blocked")
	apply := fs.Bool("apply", false, "Apply tuned changes after creating a local backup (default: dry-run diff)")
	rollback := fs.String("rollback", "", "Rollback panel using a saved backup JSON path")
	rewriteSub := fs.String("rewrite-sub", "", "Subscription URL or local file path with links/JSON/WireGuard config")
	outPath := fs.String("out", "", "Optional output file path")
	genScript := fs.String("gen-vps-script", "", "Write self-contained VPS bash tune script to path (or - for stdout)")
	sshHost := fs.String("ssh", "", "Optional SSH host (user@host or host) to run VPS script")
	sshUser := fs.String("ssh-user", "root", "SSH username")
	sshPort := fs.Int("ssh-port", 22, "SSH port")
	sshKey := fs.String("ssh-key", "", "SSH private key path")
	backupDir := fs.String("backup-dir", "", "Backup directory override")
	_ = fs.Parse(args)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	var plan paneltune.TunePlan
	if strings.TrimSpace(*fromReport) != "" {
		rep, err := filternet.LoadReportJSON(*fromReport)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Tune Error (load report): %v\n", err)
			os.Exit(1)
		}
		plan = paneltune.DeriveTunePlan(rep)
	} else if strings.TrimSpace(*preset) != "" {
		plan = paneltune.PresetTunePlan(*preset)
	} else {
		plan = paneltune.PresetTunePlan("mci-loss-2026")
	}

	if strings.TrimSpace(*genScript) != "" || strings.TrimSpace(*sshHost) != "" {
		script := paneltune.BuildVPSTuneScript(plan, paneltune.VPSTuneOptions{
			ApplySysctl:   true,
			ApplyPanels:   true,
			PinFastlyHost: plan.FastlyHealthyPOP != "",
			RestartPanels: true,
			RebindPort443: *rebind443,
		})
		if strings.TrimSpace(*genScript) == "-" {
			fmt.Print(script)
		} else if strings.TrimSpace(*genScript) != "" {
			if err := os.WriteFile(*genScript, []byte(script), 0o755); err != nil {
				fmt.Fprintf(os.Stderr, "FilterNet Tune Error (write script): %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Wrote VPS tune script to %s\n", *genScript)
		}
		if strings.TrimSpace(*sshHost) != "" {
			h := *sshHost
			u := *sshUser
			if parts := strings.SplitN(h, "@", 2); len(parts) == 2 {
				u = parts[0]
				h = parts[1]
			}
			out, err := paneltune.RunVPSTuneOverSSH(ctx, paneltune.SSHOptions{
				Host:    h,
				User:    u,
				Port:    *sshPort,
				KeyPath: *sshKey,
				DryRun:  !*apply,
			}, script)
			fmt.Print(out)
			if err != nil {
				fmt.Fprintf(os.Stderr, "FilterNet SSH Error: %v\n", err)
				os.Exit(1)
			}
		}
		return
	}

	if strings.TrimSpace(*rewriteSub) != "" {
		input := strings.TrimSpace(*rewriteSub)
		if !strings.HasPrefix(input, "http://") && !strings.HasPrefix(input, "https://") {
			if raw, err := os.ReadFile(input); err == nil {
				input = string(raw)
			}
		}
		bundle, err := paneltune.OptimizeSubscriptionOrConfig(ctx, input, plan, *insecure)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Optimize Error: %v\n", err)
			os.Exit(1)
		}
		if *outPath != "" {
			if err := os.WriteFile(*outPath, []byte(bundle.OptimizedText+"\n"), 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "FilterNet Write Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Optimized %d item(s) (%s) -> %s\n", bundle.InputCount, bundle.DetectedFormat, *outPath)
		} else {
			fmt.Println(bundle.OptimizedText)
		}
		return
	}

	if strings.TrimSpace(*rollback) != "" {
		rec, err := paneltune.LoadBackup(*rollback)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Rollback Error: %v\n", err)
			os.Exit(1)
		}
		u := *panelURL
		if u == "" {
			u = rec.TargetURL
		}
		var res *paneltune.PanelApplyResult
		switch rec.PanelType {
		case "3x-ui":
			ad := &paneltune.ThreeXUIAdapter{BaseURL: u, Username: *user, Password: *pass, TwoFactorCode: *twoFA, SessionCookie: *token, InsecureTLS: *insecure}
			res, err = ad.Rollback(ctx, *rollback)
		case "marzban", "marzneshin", "pasarguard":
			ad := &paneltune.MarzbanAdapter{PanelKind: rec.PanelType, BaseURL: u, Username: *user, Password: *pass, BearerToken: *token, InsecureTLS: *insecure}
			res, err = ad.Rollback(ctx, *rollback)
		default:
			err = fmt.Errorf("unsupported backup panel type: %s", rec.PanelType)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Rollback Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(res.Message)
		return
	}

	kind := strings.ToLower(strings.TrimSpace(*panel))
	if kind == "" {
		b, _ := json.MarshalIndent(plan, "", "  ")
		fmt.Println(string(b))
		return
	}

	switch kind {
	case "3x-ui", "x-ui", "sanaei":
		ad := &paneltune.ThreeXUIAdapter{BaseURL: *panelURL, Username: *user, Password: *pass, TwoFactorCode: *twoFA, SessionCookie: *token, InsecureTLS: *insecure, RebindPort443: *rebind443}
		if *apply {
			res, err := ad.Apply(ctx, plan, *backupDir)
			if err != nil {
				fmt.Fprintf(os.Stderr, "FilterNet Apply Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("%s\nBackup: %s\n", res.Message, res.BackupPath)
			return
		}
		prev, err := ad.Preview(ctx, plan)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Preview Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(prev.DiffText)
	case "marzban", "marzneshin", "pasarguard":
		ad := &paneltune.MarzbanAdapter{PanelKind: kind, BaseURL: *panelURL, Username: *user, Password: *pass, BearerToken: *token, BackendName: *backend, InsecureTLS: *insecure, RebindPort443: *rebind443}
		if *apply {
			res, err := ad.Apply(ctx, plan, *backupDir)
			if err != nil {
				fmt.Fprintf(os.Stderr, "FilterNet Apply Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("%s\nBackup: %s\n", res.Message, res.BackupPath)
			return
		}
		prev, err := ad.Preview(ctx, plan)
		if err != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Preview Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(prev.DiffText)
	case "hiddify":
		if strings.TrimSpace(*panelURL) != "" {
			ad := &paneltune.HiddifyAdapter{BaseURL: *panelURL, APIKey: *token, InsecureTLS: *insecure}
			prev, err := ad.Preview(ctx, plan)
			if err != nil {
				fmt.Fprintf(os.Stderr, "FilterNet Hiddify Error: %v\n", err)
				os.Exit(1)
			}
			fmt.Print(prev.DiffText)
			fmt.Println("\n--- Hiddify Manager Server Commands ---")
			fmt.Print(prev.ApplyCommands)
			return
		}
		fmt.Print(paneltune.BuildHiddifyManagerCommands(plan))
	default:
		fmt.Fprintf(os.Stderr, "Unsupported panel: %s\n", kind)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) >= 2 && (os.Args[1] == "gui" || os.Args[1] == "studio") {
		runGUISubcmd(os.Args[2:])
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "tune" {
		runTuneSubcmd(os.Args[2:])
		return
	}
	if len(os.Args) >= 4 && os.Args[1] == "diff" {
		fs := flag.NewFlagSet("diff", flag.ExitOnError)
		langDiff := fs.String("lang", "en", "Output language (en or fa)")
		asJSON := fs.Bool("json", false, "Output diff as JSON")
		_ = fs.Parse(os.Args[4:])
		oldRep, err := filternet.LoadReportJSON(os.Args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Diff Error (%s): %v\n", os.Args[2], err)
			os.Exit(1)
		}
		newRep, err := filternet.LoadReportJSON(os.Args[3])
		if err != nil {
			fmt.Fprintf(os.Stderr, "FilterNet Diff Error (%s): %v\n", os.Args[3], err)
			os.Exit(1)
		}
		d := filternet.CompareReports(oldRep, newRep)
		if *asJSON {
			data, _ := json.MarshalIndent(d, "", "  ")
			fmt.Println(string(data))
			return
		}
		fmt.Print(filternet.FormatReportDiff(d, *langDiff))
		return
	}

	outHTML := flag.String("o", "filternet-report.html", "Output HTML forensic report path")
	outJSON := flag.String("json", "", "Optional output JSON path")
	lang := flag.String("lang", "fa", "Default report language (fa or en)")
	region := flag.String("region", "global", "Region profile to fetch dynamically (ir, cn, ru, tr, af, id, br, global)")
	regionURL := flag.String("region-url", "", "Optional custom region config URL template")
	iface := flag.String("i", "", "Network interface name or source IPv4 to bind")
	srcIP := flag.String("source-ip", "", "Explicit local IPv4 source address")
	redact := flag.Bool("redact", true, "Mask local/subscriber IP addresses in report")
	quick := flag.Bool("quick", false, "Skip slow cloud endpoints and shorten speedtest")
	noSpeed := flag.Bool("no-speedtest", false, "Skip domestic vs international throughput test")
	opLabel := flag.String("operator", "", "Optional ISP/operator label")
	verFlag := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *verFlag {
		fmt.Printf("%s Go Engine v%s (%s) by %s\n", filternet.AppName, filternet.Version, filternet.Brand, filternet.Author)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 105*time.Second)
	defer cancel()

	opts := filternet.Options{
		OutputHTMLPath:  *outHTML,
		OutputJSONPath:  *outJSON,
		WriteHTML:       true,
		Lang:            *lang,
		Region:          *region,
		RegionConfigURL: *regionURL,
		InterfaceName:   *iface,
		SourceIP:        *srcIP,
		RedactIP:        *redact,
		Quick:           *quick,
		SkipSpeedtest:   *noSpeed,
		OperatorLabel:   *opLabel,
		OnProgress: func(p filternet.Progress) {
			fmt.Fprintf(os.Stderr, "[%3d%%] %s: %s\n", p.Percent, strings.ToUpper(p.Stage), p.Detail)
		},
	}

	rep, err := filternet.Run(ctx, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FilterNet Go Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\n%s v%s (%s) — Go Forensic Engine\n", rep.App, rep.Version, rep.Brand)
	fmt.Printf("Region           : %s (%s)\n", rep.Region, rep.RegionConfigSource)
	fmt.Printf("Verdict          : %s (Score: %d/100, Severity: %s)\n", rep.Summary.RootCauseVerdict, rep.Summary.HealthScore, rep.Summary.CensorshipSeverity)
	fmt.Printf("Domestic         : %.2f Mbps ↓ (1-conn %.2f / %d-conn %.2f)", rep.Speedtest.Domestic.DownloadMbps, rep.Speedtest.Domestic.SingleStreamMbps, rep.Speedtest.Domestic.MultiStreamCount, rep.Speedtest.Domestic.MultiStreamMbps)
	if rep.Speedtest.Domestic.UploadSupported {
		fmt.Printf(" / %.2f Mbps ↑", rep.Speedtest.Domestic.UploadMbps)
	}
	fmt.Printf(" (p50 %.1f ms | %s)\n", rep.Speedtest.DomesticTier.MedianMs, rep.Speedtest.Domestic.Provider)
	fmt.Printf("International    : %.2f Mbps ↓ (1-conn %.2f / %d-conn %.2f)", rep.Speedtest.International.DownloadMbps, rep.Speedtest.International.SingleStreamMbps, rep.Speedtest.International.MultiStreamCount, rep.Speedtest.International.MultiStreamMbps)
	if rep.Speedtest.International.UploadSupported {
		fmt.Printf(" / %.2f Mbps ↑", rep.Speedtest.International.UploadMbps)
	}
	fmt.Printf(" (p50 %.1f ms | %s)\n", rep.Speedtest.ForeignTier.MedianMs, rep.Speedtest.International.Provider)
	fmt.Printf("Evasion / Stack  : %s (%s)\n", strings.Join(rep.Summary.RecommendedProtocols, ", "), rep.Summary.RecommendedFragment)
	fmt.Printf("DPI Profile      : %s | Reality SNI: %s\n", rep.Summary.DPIProfile, rep.Summary.RecommendedRealitySNI)
	ls := rep.Summary.LayerScores
	fmt.Printf("6-Layer Scores   : DNS=%d EncDNS=%d Transport=%d DPI=%d CDN=%d Speed=%d\n", ls.DNS, ls.EncryptedDNS, ls.Transport, ls.DPI, ls.CDNCloud, ls.Speed)
	if len(rep.Summary.DPIFingerprint) > 0 {
		fmt.Printf("DPI Fingerprint  : %s\n", strings.Join(rep.Summary.DPIFingerprint, ", "))
	}
	if len(rep.Summary.WorkingEvasions) > 0 {
		fmt.Printf("Working Evasions : %s\n", strings.Join(rep.Summary.WorkingEvasions, ", "))
	}
	fmt.Printf("HTML Report Path : %s\n", rep.HTMLPath)
}
