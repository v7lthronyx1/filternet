package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/history"
	"github.com/v7lthronyx1/filternet/pkg/studio"
	"github.com/v7lthronyx1/filternet/pkg/update"
)

const (
	ExitOK      = 0
	ExitError   = 1
	ExitUsage   = 2
	ExitStopped = 130
)

type Env struct {
	Program    string
	In         io.Reader
	Out        io.Writer
	Err        io.Writer
	ReportsDir string
	Getenv     func(string) string
	ReadSecret func(ctx context.Context, prompt string) (string, error)
	Scan       func(ctx context.Context, opts filternet.Options) (*filternet.Report, error)
	Studio     func(ctx context.Context, opts studio.Options) error
	Updates    update.Checker
	Minute     time.Duration
}

type command struct {
	run  func(*Env, context.Context, []string) int
	args string
	help string
}

var commands map[string]command

var aliases = map[string]string{"site": "sites", "configs": "links", "studio": "gui"}

func init() {
	commands = map[string]command{
		"scan":    {(*Env).scan, "[options]", "Run the full scan and write the HTML report"},
		"sites":   {(*Env).sites, "<domain> ...", "Check why a site does not open"},
		"links":   {(*Env).links, "<file | subscription URL | link | -> ...", "Test the servers behind proxy links"},
		"history": {(*Env).history, "[list | show | compare | delete | import]", "Work with saved scans"},
		"monitor": {(*Env).monitor, "[options]", "Repeat a quick scan and report changes"},
		"tune":    {(*Env).tune, "[options]", "Tune a panel, a VPS or a subscription from a scan"},
		"diff":    {(*Env).diff, "<old.json> <new.json>", "Compare two report files"},
		"gui":     {(*Env).gui, "[options]", "Open Desktop Studio"},
		"update":  {(*Env).update, "", "Check for a newer version"},
		"version": {(*Env).version, "", "Print the version"},
	}
}

func Known(name string) bool {
	if name == "help" {
		return true
	}
	if a, ok := aliases[name]; ok {
		name = a
	}
	_, ok := commands[name]
	return ok
}

func SystemEnv(program string) *Env {
	return &Env{
		Program:    program,
		In:         os.Stdin,
		Out:        os.Stdout,
		Err:        os.Stderr,
		Getenv:     os.Getenv,
		ReadSecret: terminalSecret(),
		Scan:       filternet.Run,
		Studio:     studio.Run,
		Updates:    update.Checker{CachePath: update.DefaultCachePath()},
		Minute:     time.Minute,
	}
}

func Main(program string, args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return SystemEnv(program).Run(ctx, args)
}

func (e *Env) Run(ctx context.Context, args []string) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		if len(args) == 1 {
			switch strings.TrimLeft(args[0], "-") {
			case "h", "help":
				e.usage(e.Out)
				return ExitOK
			case "version":
				return e.version(ctx, nil)
			}
		}
		return e.scan(ctx, args)
	}
	name := args[0]
	if name == "help" {
		if len(args) > 1 && Known(args[1]) && args[1] != "help" {
			return e.Run(ctx, []string{args[1], "-h"})
		}
		e.usage(e.Out)
		return ExitOK
	}
	if a, ok := aliases[name]; ok {
		name = a
	}
	cmd, ok := commands[name]
	if !ok {
		fmt.Fprintf(e.Err, "Unknown command %q.\n\n", args[0])
		e.usage(e.Err)
		return ExitUsage
	}
	return cmd.run(e, ctx, args[1:])
}

func (e *Env) usage(w io.Writer) {
	fmt.Fprintf(w, "%s v%s (%s)\n\nUsage: %s <command> [options]\n\nCommands:\n", filternet.AppName, filternet.Version, filternet.Brand, e.Program)
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(w, "  %-9s %s\n", n, commands[n].help)
	}
	fmt.Fprintf(w, "\nRun %q for the options of one command.\n", e.Program+" help <command>")
}

func (e *Env) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(e.Err)
	fs.Usage = func() {
		c := commands[name]
		fmt.Fprintf(e.Err, "%s\n\nUsage: %s %s %s\n", c.help, e.Program, name, c.args)
		any := false
		fs.VisitAll(func(*flag.Flag) { any = true })
		if any {
			fmt.Fprintln(e.Err, "\nOptions:")
			fs.PrintDefaults()
		}
	}
	return fs
}

func parseMixed(fs *flag.FlagSet, args []string) ([]string, error) {
	var words []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return words, nil
		}
		rest := fs.Args()
		if used := len(args) - len(rest); used > 0 && args[used-1] == "--" {
			return append(words, rest...), nil
		}
		words = append(words, rest[0])
		args = rest[1:]
	}
}

func usageCode(err error) int {
	if errors.Is(err, flag.ErrHelp) {
		return ExitOK
	}
	return ExitUsage
}

func (e *Env) fail(what string, err error) int {
	fmt.Fprintf(e.Err, "FilterNet %s Error: %v\n", what, err)
	return ExitError
}

func (e *Env) bad(format string, args ...any) int {
	fmt.Fprintf(e.Err, format+"\n", args...)
	return ExitUsage
}

func (e *Env) printJSON(v any) int {
	enc := json.NewEncoder(e.Out)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return e.fail("Output", err)
	}
	return ExitOK
}

func (e *Env) store() *history.Store { return history.Open(e.ReportsDir) }

func langFlag(fs *flag.FlagSet) *string {
	return fs.String("lang", "en", "Output language, en or fa")
}

func pick(lang string, pair [2]string) string {
	if lang == "fa" {
		return pair[1]
	}
	return pair[0]
}

func (e *Env) version(context.Context, []string) int {
	fmt.Fprintf(e.Out, "%s v%s (%s) by %s\n", filternet.AppName, filternet.Version, filternet.Brand, filternet.Author)
	return ExitOK
}

func (e *Env) update(ctx context.Context, args []string) int {
	fs := e.flags("update")
	asJSON := fs.Bool("json", false, "Print JSON")
	lang := langFlag(fs)
	if _, err := parseMixed(fs, args); err != nil {
		return usageCode(err)
	}
	info, err := e.Updates.Check(ctx, true)
	if err != nil {
		return e.fail("Update", errors.New(filternet.CompactNetErr(err)))
	}
	if *asJSON {
		return e.printJSON(info)
	}
	if info.Newer {
		fmt.Fprintf(e.Out, pick(*lang, [2]string{"Version %s is out. You have %s.\n%s\n", "نسخه‌ی %s منتشر شده است. نسخه‌ی شما %s است.\n%s\n"}), info.Latest, info.Current, info.URL)
		return ExitOK
	}
	fmt.Fprintf(e.Out, pick(*lang, [2]string{"You have the latest version, %s.\n", "نسخه‌ی شما (%s) آخرین نسخه است.\n"}), info.Current)
	return ExitOK
}

func (e *Env) gui(ctx context.Context, args []string) int {
	fs := e.flags("gui")
	addr := fs.String("addr", "127.0.0.1:0", "Loopback bind address")
	lang := fs.String("lang", "", "UI language, fa or en (default: the last one used)")
	noLaunch := fs.Bool("no-launch", false, "Do not open the app window")
	loadReport := fs.String("load-report", "", "FilterNet JSON report to open")
	if err := fs.Parse(args); err != nil {
		return usageCode(err)
	}
	if err := e.Studio(ctx, studio.Options{Addr: *addr, Lang: *lang, NoLaunch: *noLaunch, LoadReportPath: *loadReport}); err != nil {
		return e.fail("Studio", err)
	}
	return ExitOK
}

func (e *Env) diff(_ context.Context, args []string) int {
	fs := e.flags("diff")
	lang := langFlag(fs)
	asJSON := fs.Bool("json", false, "Print JSON")
	files, err := parseMixed(fs, args)
	if err != nil {
		return usageCode(err)
	}
	if len(files) != 2 {
		return e.bad("Give two report files: %s diff old.json new.json", e.Program)
	}
	var reps [2]*filternet.Report
	for i, f := range files {
		if reps[i], err = filternet.LoadReportJSON(f); err != nil {
			return e.fail("Diff", fmt.Errorf("%s: %w", f, err))
		}
	}
	return e.printDiff(reps[0], reps[1], *lang, *asJSON)
}

func (e *Env) printDiff(before, after *filternet.Report, lang string, asJSON bool) int {
	d := filternet.CompareReports(before, after)
	if asJSON {
		return e.printJSON(d)
	}
	fmt.Fprint(e.Out, filternet.FormatReportDiff(d, lang))
	return ExitOK
}
