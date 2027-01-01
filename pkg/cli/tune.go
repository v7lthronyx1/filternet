package cli

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/paneltune"
)

const (
	envPanelPass  = "FILTERNET_PANEL_PASS"
	envPanelToken = "FILTERNET_PANEL_TOKEN"
)

type tuneFlags struct {
	panel, panelURL, user, pass, token, backend, twoFA *string
	passStdin, askToken, insecure, rebind443, apply    *bool
	backupDir                                          *string
}

func (e *Env) secrets(ctx context.Context, f tuneFlags) error {
	if *f.pass != "" || *f.token != "" {
		fmt.Fprintln(e.Err, "Note: a password or token typed in the command stays in the shell history. Leave it out to be asked for it.")
	}
	if *f.passStdin {
		line, err := bufio.NewReader(e.In).ReadString('\n')
		if line = strings.TrimRight(line, "\r\n"); line == "" {
			if err == nil {
				err = errNoSecret
			}
			return fmt.Errorf("read the password from standard input: %w", err)
		}
		*f.pass = line
	}
	if *f.pass == "" {
		*f.pass = e.Getenv(envPanelPass)
	}
	if *f.token == "" {
		*f.token = e.Getenv(envPanelToken)
	}
	ask := func(prompt, variable string) (string, error) {
		if e.ReadSecret == nil {
			return "", fmt.Errorf("%w: run this in a terminal to be asked for it, or set %s", errNoSecret, variable)
		}
		v, err := e.ReadSecret(ctx, prompt)
		if err == nil && v == "" {
			err = errNoSecret
		}
		return v, err
	}
	var err error
	if *f.askToken && *f.token == "" {
		if *f.token, err = ask("Panel token (hidden): ", envPanelToken); err != nil {
			return err
		}
	}
	if *f.user != "" && *f.pass == "" && *f.token == "" {
		if *f.pass, err = ask(fmt.Sprintf("Password for %s (hidden): ", *f.user), envPanelPass); err != nil {
			return err
		}
	}
	return nil
}

type panelAdapter interface {
	Preview(ctx context.Context, plan paneltune.TunePlan) (*paneltune.PanelPreview, error)
	Apply(ctx context.Context, plan paneltune.TunePlan, backupDir string) (*paneltune.PanelApplyResult, error)
	Rollback(ctx context.Context, backupPath string) (*paneltune.PanelApplyResult, error)
}

func (f tuneFlags) adapter(kind, url string) panelAdapter {
	switch kind {
	case "3x-ui", "x-ui", "sanaei":
		return &paneltune.ThreeXUIAdapter{BaseURL: url, Username: *f.user, Password: *f.pass, TwoFactorCode: *f.twoFA, SessionCookie: *f.token, InsecureTLS: *f.insecure, RebindPort443: *f.rebind443}
	case "marzban", "marzneshin", "pasarguard":
		return &paneltune.MarzbanAdapter{PanelKind: kind, BaseURL: url, Username: *f.user, Password: *f.pass, BearerToken: *f.token, BackendName: *f.backend, InsecureTLS: *f.insecure, RebindPort443: *f.rebind443}
	}
	return nil
}

func addTuneFlags(fs *flag.FlagSet) tuneFlags {
	return tuneFlags{
		panel:     fs.String("panel", "", "Target panel (3x-ui, marzban, marzneshin, pasarguard, hiddify)"),
		panelURL:  fs.String("url", "", "Panel base URL"),
		user:      fs.String("user", "", "Panel admin username; the password is then asked for without showing it"),
		pass:      fs.String("pass", "", "Panel admin password (stays in the shell history; better: leave it out, or set "+envPanelPass+")"),
		passStdin: fs.Bool("pass-stdin", false, "Read the panel password from standard input"),
		token:     fs.String("token", "", "Panel API key, bearer token or session cookie (better: -ask-token, or set "+envPanelToken+")"),
		askToken:  fs.Bool("ask-token", false, "Ask for the panel token without showing it"),
		backend:   fs.String("backend", "", "Marzneshin backend name (optional)"),
		twoFA:     fs.String("2fa", "", "3x-ui 2FA code (optional)"),
		insecure:  fs.Bool("insecure", false, "Skip TLS certificate verification"),
		rebind443: fs.Bool("rebind-443", false, "Rebind first Reality inbound to port 443 when alt ports blocked"),
		apply:     fs.Bool("apply", false, "Apply tuned changes after creating a local backup (default: dry-run diff)"),
		backupDir: fs.String("backup-dir", "", "Backup directory override"),
	}
}

func (e *Env) tune(parent context.Context, args []string) int {
	fs := e.flags("tune")
	f := addTuneFlags(fs)
	fromReport := fs.String("from-report", "", "Path to FilterNet JSON report")
	fromHistory := fs.String("from-history", "", "Number or ID of a saved scan; 1 is the newest")
	preset := fs.String("preset", "", "Operator preset (gfw-tcp-quota-2027, mci-loss-2026, irancell-antifrag-2026, tci-http302-2026)")
	rollback := fs.String("rollback", "", "Rollback panel using a saved backup JSON path")
	rewriteSub := fs.String("rewrite-sub", "", "Subscription URL or local file path with links/JSON/WireGuard config")
	outPath := fs.String("out", "", "Optional output file path")
	genScript := fs.String("gen-vps-script", "", "Write self-contained VPS bash tune script to path (or - for stdout)")
	genICMPTunnel := fs.String("gen-icmp-tunnel", "", "Directory path to write relay-icmp-wg.sh and exit-icmp-wg.sh (or - for stdout)")
	relayIP := fs.String("relay-ip", "", "Domestic relay public IPv4 for ICMP+WireGuard generator")
	exitIP := fs.String("exit-ip", "", "Foreign exit public IPv4 for ICMP+WireGuard generator")
	sshHost := fs.String("ssh", "", "Optional SSH host (user@host or host) to run VPS script")
	sshUser := fs.String("ssh-user", "root", "SSH username")
	sshPort := fs.Int("ssh-port", 22, "SSH port")
	sshKey := fs.String("ssh-key", "", "SSH private key path")
	words, err := parseMixed(fs, args)
	if err != nil {
		return usageCode(err)
	}
	if len(words) > 0 {
		return e.bad("Unexpected argument %q. Run %q for the options.", words[0], e.Program+" help tune")
	}

	var plan paneltune.TunePlan
	switch {
	case strings.TrimSpace(*fromReport) != "":
		rep, err := filternet.LoadReportJSON(*fromReport)
		if err != nil {
			return e.fail("Tune", fmt.Errorf("load report: %w", err))
		}
		plan = paneltune.DeriveTunePlan(rep)
	case strings.TrimSpace(*fromHistory) != "":
		store := e.store()
		it, err := findItem(store.List(), *fromHistory)
		if err != nil {
			return e.fail("Tune", err)
		}
		rep, err := store.Load(it.Path)
		if err != nil {
			return e.fail("Tune", err)
		}
		plan = paneltune.DeriveTunePlan(rep)
	case strings.TrimSpace(*preset) != "":
		plan = paneltune.PresetTunePlan(*preset)
	default:
		plan = paneltune.PresetTunePlan("mci-loss-2026")
	}

	if strings.TrimSpace(*genICMPTunnel) != "" {
		return e.genICMPTunnelBundle(strings.TrimSpace(*genICMPTunnel), *relayIP, *exitIP)
	}
	if strings.TrimSpace(*genScript) != "" || strings.TrimSpace(*sshHost) != "" {
		return e.tuneServer(parent, plan, *f.rebind443, *genScript, paneltune.SSHOptions{Host: *sshHost, User: *sshUser, Port: *sshPort, KeyPath: *sshKey, DryRun: !*f.apply})
	}
	if strings.TrimSpace(*rewriteSub) != "" {
		ctx, cancel := context.WithTimeout(parent, 90*time.Second)
		defer cancel()
		return e.tuneLinks(ctx, plan, strings.TrimSpace(*rewriteSub), *outPath, *f.insecure)
	}

	kind := strings.ToLower(strings.TrimSpace(*f.panel))
	if strings.TrimSpace(*rollback) != "" {
		rec, err := paneltune.LoadBackup(*rollback)
		if err != nil {
			return e.fail("Rollback", err)
		}
		url := *f.panelURL
		if url == "" {
			url = rec.TargetURL
		}
		if f.adapter(rec.PanelType, url) == nil {
			return e.fail("Rollback", fmt.Errorf("unsupported backup panel type: %s", rec.PanelType))
		}
		if err := e.secrets(parent, f); err != nil {
			return e.fail("Rollback", err)
		}
		ctx, cancel := context.WithTimeout(parent, 90*time.Second)
		defer cancel()
		res, err := f.adapter(rec.PanelType, url).Rollback(ctx, *rollback)
		if err != nil {
			return e.fail("Rollback", err)
		}
		fmt.Fprintln(e.Out, res.Message)
		return ExitOK
	}

	if kind == "" {
		return e.printJSON(plan)
	}
	if kind == "hiddify" && strings.TrimSpace(*f.panelURL) == "" {
		fmt.Fprint(e.Out, paneltune.BuildHiddifyManagerCommands(plan))
		return ExitOK
	}
	if kind != "hiddify" && f.adapter(kind, "") == nil {
		return e.bad("Unsupported panel: %s", kind)
	}
	if strings.TrimSpace(*f.panelURL) == "" {
		return e.bad("Give the panel address with -url.")
	}
	if err := e.secrets(parent, f); err != nil {
		return e.fail("Panel", err)
	}
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	defer cancel()
	if kind == "hiddify" {
		prev, err := (&paneltune.HiddifyAdapter{BaseURL: *f.panelURL, APIKey: *f.token, InsecureTLS: *f.insecure}).Preview(ctx, plan)
		if err != nil {
			return e.fail("Hiddify", err)
		}
		fmt.Fprint(e.Out, prev.DiffText)
		fmt.Fprintln(e.Out, "\n--- Hiddify Manager Server Commands ---")
		fmt.Fprint(e.Out, prev.ApplyCommands)
		return ExitOK
	}
	ad := f.adapter(kind, *f.panelURL)
	if *f.apply {
		res, err := ad.Apply(ctx, plan, *f.backupDir)
		if err != nil {
			if res != nil && res.BackupPath != "" {
				fmt.Fprintf(e.Err, "Backup made before the change: %s\n", res.BackupPath)
			}
			return e.fail("Apply", err)
		}
		fmt.Fprintf(e.Out, "%s\nBackup: %s\n", res.Message, res.BackupPath)
		return ExitOK
	}
	prev, err := ad.Preview(ctx, plan)
	if err != nil {
		return e.fail("Preview", err)
	}
	fmt.Fprint(e.Out, prev.DiffText)
	return ExitOK
}

func (e *Env) tuneServer(parent context.Context, plan paneltune.TunePlan, rebind bool, genScript string, ssh paneltune.SSHOptions) int {
	script := paneltune.BuildVPSTuneScript(plan, paneltune.VPSTuneOptions{
		ApplySysctl:   true,
		ApplyPanels:   true,
		PinFastlyHost: plan.FastlyHealthyPOP != "",
		RestartPanels: true,
		RebindPort443: rebind,
	})
	switch path := strings.TrimSpace(genScript); path {
	case "":
	case "-":
		fmt.Fprint(e.Out, script)
	default:
		if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
			return e.fail("Tune", fmt.Errorf("write script: %w", err))
		}
		fmt.Fprintf(e.Out, "Wrote VPS tune script to %s\n", path)
	}
	if strings.TrimSpace(ssh.Host) == "" {
		return ExitOK
	}
	if u, h, ok := strings.Cut(ssh.Host, "@"); ok {
		ssh.User, ssh.Host = u, h
	}
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	defer cancel()
	out, err := paneltune.RunVPSTuneOverSSH(ctx, ssh, script)
	fmt.Fprint(e.Out, out)
	if err != nil {
		return e.fail("SSH", err)
	}
	return ExitOK
}

func (e *Env) tuneLinks(ctx context.Context, plan paneltune.TunePlan, input, outPath string, insecure bool) int {
	if !strings.HasPrefix(input, "http://") && !strings.HasPrefix(input, "https://") {
		if raw, err := os.ReadFile(input); err == nil {
			input = string(raw)
		} else if !strings.Contains(input, "://") {
			return e.fail("Optimize", err)
		}
	}
	bundle, err := paneltune.OptimizeSubscriptionOrConfig(ctx, input, plan, insecure)
	if err != nil {
		return e.fail("Optimize", err)
	}
	if outPath == "" {
		fmt.Fprintln(e.Out, bundle.OptimizedText)
		return ExitOK
	}
	if err := os.WriteFile(outPath, []byte(bundle.OptimizedText+"\n"), 0o600); err != nil {
		return e.fail("Write", err)
	}
	fmt.Fprintf(e.Out, "Optimized %d item(s) (%s) -> %s\n", bundle.InputCount, bundle.DetectedFormat, outPath)
	return ExitOK
}

func (e *Env) genICMPTunnelBundle(outDir, relayIP, exitIP string) int {
	bundle, err := paneltune.BuildICMPTunnelScripts(paneltune.ICMPTunnelConfig{
		RelayPublicIP: relayIP,
		ExitPublicIP:  exitIP,
	})
	if err != nil {
		return e.fail("ICMPTunnel", err)
	}
	if outDir == "-" {
		fmt.Fprintln(e.Out, bundle.ExitScript)
		fmt.Fprintln(e.Out, bundle.RelayScript)
		return ExitOK
	}
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return e.fail("ICMPTunnel", err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "exit-icmp-wg.sh"), []byte(bundle.ExitScript), 0o755); err != nil {
		return e.fail("ICMPTunnel", err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "relay-icmp-wg.sh"), []byte(bundle.RelayScript), 0o755); err != nil {
		return e.fail("ICMPTunnel", err)
	}
	fmt.Fprintf(e.Out, "Wrote exit-icmp-wg.sh and relay-icmp-wg.sh to %s\n", outDir)
	return ExitOK
}

var errInterrupted = errors.New("stopped")
