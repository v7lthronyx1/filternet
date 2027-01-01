package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
)

func (e *Env) scan(parent context.Context, args []string) int {
	fs := e.flags("scan")
	outHTML := fs.String("o", "filternet-report.html", "Output HTML forensic report path")
	outJSON := fs.String("json", "", "Optional output JSON path")
	lang := fs.String("lang", "fa", "Default report language (fa or en)")
	region := fs.String("region", "global", "Region profile to fetch dynamically (ir, cn, ru, tr, af, id, br, global)")
	regionURL := fs.String("region-url", "", "Optional custom region config URL template")
	iface := fs.String("i", "", "Network interface name or source IPv4 to bind")
	srcIP := fs.String("source-ip", "", "Explicit local IPv4 source address")
	redact := fs.Bool("redact", true, "Mask local/subscriber IP addresses in report")
	quick := fs.Bool("quick", false, "Skip slow cloud and provider checks and shorten the speed test")
	noSpeed := fs.Bool("no-speedtest", false, "Skip domestic vs international throughput test")
	opLabel := fs.String("operator", "", "Optional ISP/operator label")
	noHistory := fs.Bool("no-history", false, "Do not keep this scan in the history that Desktop Studio also shows")
	verFlag := fs.Bool("version", false, "Print version and exit")
	words, err := parseMixed(fs, args)
	if err != nil {
		return usageCode(err)
	}
	if *verFlag {
		return e.version(parent, nil)
	}
	if len(words) > 0 {
		return e.bad("Unexpected argument %q. Run %q for the options.", words[0], e.Program+" help scan")
	}

	ctx, cancel := context.WithTimeout(parent, 150*time.Second)
	defer cancel()
	rep, err := e.Scan(ctx, filternet.Options{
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
			fmt.Fprintf(e.Err, "[%3d%%] %s: %s\n", p.Percent, strings.ToUpper(p.Stage), p.Detail)
		},
	})
	if errors.Is(err, filternet.ErrCanceled) {
		fmt.Fprintln(e.Err, "Scan stopped. Nothing was saved.")
		return ExitStopped
	}
	if err != nil {
		return e.fail("Scan", err)
	}
	printScan(e.Out, rep)
	if !*noHistory {
		if _, err := e.store().Save(rep); err != nil {
			fmt.Fprintf(e.Err, "The scan was not added to the history: %v\n", err)
		}
	}
	return ExitOK
}

func printScan(w io.Writer, rep *filternet.Report) {
	fmt.Fprintf(w, "\n%s v%s (%s) — Go Forensic Engine\n", rep.App, rep.Version, rep.Brand)
	s := rep.Summary
	if s.TunnelInPath {
		fmt.Fprintln(w, "Attention        : A VPN or proxy is in the path. These results describe it, not your ISP.")
		fmt.Fprintln(w, "                   Turn it off, or choose the real interface with -i, and scan again.")
	}
	fmt.Fprintf(w, "Region           : %s (%s)\n", rep.Region, rep.RegionConfigSource)
	fmt.Fprintf(w, "Verdict          : %s (Score: %d/100, Severity: %s)\n", s.RootCauseVerdict, s.HealthScore, s.CensorshipSeverity)
	speed := func(label string, side filternet.SpeedtestSide, tier filternet.LatencyTier) {
		if side.Provider == "" {
			fmt.Fprintf(w, "%-17s: not measured\n", label)
			return
		}
		fmt.Fprintf(w, "%-17s: %.2f Mbps ↓ (1-conn %.2f / %d-conn %.2f)", label, side.DownloadMbps, side.SingleStreamMbps, side.MultiStreamCount, side.MultiStreamMbps)
		if side.UploadSupported {
			fmt.Fprintf(w, " / %.2f Mbps ↑", side.UploadMbps)
		}
		fmt.Fprintf(w, " (p50 %.1f ms | %s)\n", tier.MedianMs, side.Provider)
	}
	speed("Domestic", rep.Speedtest.Domestic, rep.Speedtest.DomesticTier)
	speed("International", rep.Speedtest.International, rep.Speedtest.ForeignTier)
	fmt.Fprintf(w, "Evasion / Stack  : %s (%s)\n", strings.Join(s.RecommendedProtocols, ", "), s.RecommendedFragment)
	fmt.Fprintf(w, "DPI Profile      : %s | Reality SNI: %s\n", s.DPIProfile, s.RecommendedRealitySNI)
	ls := s.LayerScores
	fmt.Fprintf(w, "6-Layer Scores   : DNS=%d EncDNS=%d Transport=%d DPI=%d CDN=%d Speed=%d\n", ls.DNS, ls.EncryptedDNS, ls.Transport, ls.DPI, ls.CDNCloud, ls.Speed)
	if len(s.DPIFingerprint) > 0 {
		fmt.Fprintf(w, "DPI Fingerprint  : %s\n", strings.Join(s.DPIFingerprint, ", "))
	}
	if len(s.WorkingEvasions) > 0 {
		fmt.Fprintf(w, "Working Evasions : %s\n", strings.Join(s.WorkingEvasions, ", "))
	}
	if rep.Paths != nil {
		printPaths(w, rep.Paths)
	}
	if rep.HTMLPath != "" {
		fmt.Fprintf(w, "HTML Report Path : %s\n", rep.HTMLPath)
	}
}

var pathText = map[string]string{
	filternet.PathOpen:         "works",
	filternet.PathFlowCutoff:   "stops after %d packets",
	filternet.PathFlowSlowed:   "slows down after 16 KB",
	filternet.PathIPGreylisted: "connects, then no answer under any name",
	filternet.PathIPBlocked:    "no connection",
	filternet.PathNameFiltered: "cut when its name is seen",
	filternet.PathUnclear:      "unclear",
	filternet.PathNotFinished:  "not finished in time",
}

func printPaths(w io.Writer, p *filternet.PathReport) {
	label := "Providers"
	for _, x := range p.Providers {
		text := pathText[x.Status]
		if x.Status == filternet.PathFlowCutoff {
			text = fmt.Sprintf(text, x.StoppedPackets)
		}
		fmt.Fprintf(w, "%-17s: %-18s %s\n", label, x.Provider, text)
		label = ""
	}
	label = "UDP loss"
	for _, u := range p.UDP {
		kind := "small packets"
		if u.Kind == filternet.UDPKindLarge {
			kind = "1200-byte packets"
		}
		fmt.Fprintf(w, "%-17s: %-18s %.0f%% of %s\n", label, u.Target, u.LossPct, kind)
		label = ""
	}
}
