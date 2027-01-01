package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/history"
)

func localTime(utc string) string {
	t, err := time.Parse(time.RFC3339, utc)
	if err != nil {
		return utc
	}
	return t.Local().Format("2006-01-02 15:04")
}

func findItem(items []history.Item, word string) (history.Item, error) {
	if n, err := strconv.Atoi(word); err == nil {
		if n < 1 || n > len(items) {
			return history.Item{}, fmt.Errorf("there is no scan number %d; the history has %d", n, len(items))
		}
		return items[n-1], nil
	}
	for _, it := range items {
		if strings.EqualFold(it.ID, word) {
			return it, nil
		}
	}
	return history.Item{}, fmt.Errorf("no scan is called %q; use its number or its FN- ID", word)
}

func (e *Env) history(ctx context.Context, args []string) int {
	fs := e.flags("history")
	limit := fs.Int("n", 20, "list: how many scans to show, newest first; 0 for all")
	operator := fs.String("operator", "", "list: only scans of this ISP label")
	asJSON := fs.Bool("json", false, "Print JSON")
	htmlOut := fs.String("html", "", "show: write the full HTML report to this file")
	yes := fs.Bool("yes", false, "delete: do not ask")
	lang := langFlag(fs)
	words, err := parseMixed(fs, args)
	if err != nil {
		return usageCode(err)
	}
	action := "list"
	if len(words) > 0 {
		action, words = words[0], words[1:]
	}
	store := e.store()
	items := store.List()

	switch action {
	case "list":
		if len(words) > 0 {
			return e.bad("Unexpected argument %q.", words[0])
		}
		return e.historyList(items, *limit, *operator, *asJSON)
	case "show":
		if len(words) != 1 {
			return e.bad("Name one scan: %s history show 1", e.Program)
		}
		it, err := findItem(items, words[0])
		if err != nil {
			return e.fail("History", err)
		}
		rep, err := store.Load(it.Path)
		if err != nil {
			return e.fail("History", err)
		}
		if *htmlOut != "" {
			rep.Lang = *lang
			if rep.HTMLPath, err = filternet.RenderHTMLFile(rep, *htmlOut); err != nil {
				return e.fail("History", err)
			}
		}
		if *asJSON {
			return e.printJSON(rep)
		}
		fmt.Fprintf(e.Out, "%s  %s  %s\n", rep.ReportID, localTime(rep.GeneratedAtUTC), rep.OperatorLabel)
		printScan(e.Out, rep)
		findings := rep.Summary.FindingsEN
		if *lang == "fa" {
			findings = rep.Summary.FindingsFA
		}
		for _, f := range findings {
			fmt.Fprintf(e.Out, "  - %s\n", f)
		}
		return ExitOK
	case "compare":
		if len(words) == 0 {
			words = []string{"2", "1"}
		}
		if len(words) != 2 {
			return e.bad("Name two scans, the older one first: %s history compare 2 1", e.Program)
		}
		var reps [2]*filternet.Report
		for i, w := range words {
			it, err := findItem(items, w)
			if err != nil {
				return e.fail("History", err)
			}
			if reps[i], err = store.Load(it.Path); err != nil {
				return e.fail("History", err)
			}
		}
		return e.printDiff(reps[0], reps[1], *lang, *asJSON)
	case "delete":
		return e.historyDelete(ctx, store, items, words, *yes)
	case "import":
		if len(words) == 0 {
			return e.bad("Name at least one JSON report to import.")
		}
		failed := 0
		for _, f := range words {
			raw, err := os.ReadFile(f)
			var rep *filternet.Report
			if err == nil {
				rep, err = history.ParseReport(raw)
			}
			if err == nil {
				_, err = store.Import(rep)
			}
			if err != nil {
				failed++
				fmt.Fprintf(e.Err, "%s: %v\n", f, err)
				continue
			}
			fmt.Fprintf(e.Out, "Imported %s from %s\n", rep.ReportID, f)
		}
		if failed > 0 {
			return ExitError
		}
		return ExitOK
	}
	return e.bad("Unknown action %q. Use list, show, compare, delete or import.", action)
}

func (e *Env) historyList(items []history.Item, limit int, operator string, asJSON bool) int {
	type row struct {
		Number int `json:"number"`
		history.Item
	}
	rows := []row{}
	for i, it := range items {
		if operator != "" && !strings.EqualFold(it.Operator, operator) {
			continue
		}
		if limit > 0 && len(rows) == limit {
			break
		}
		rows = append(rows, row{i + 1, it})
	}
	if asJSON {
		return e.printJSON(rows)
	}
	if len(rows) == 0 {
		fmt.Fprintf(e.Out, "No saved scans. Run %q to make the first one.\n", e.Program+" scan")
		return ExitOK
	}
	fmt.Fprintf(e.Out, "%4s  %-16s  %5s  %-34s %7s  %-15s %s\n", "#", "Date", "Score", "Verdict", "Methods", "Dom / Intl Mbps", "ISP")
	for _, r := range rows {
		speed := "-"
		if r.SpeedTested {
			speed = fmt.Sprintf("%.1f / %.1f", r.DomMbps, r.IntlMbps)
		}
		fmt.Fprintf(e.Out, "%4d  %-16s  %5d  %-34s %3d/%-3d  %-15s %s\n", r.Number, localTime(r.CreatedUTC), r.Score, r.Verdict, r.Passed, r.Probes, speed, r.Operator)
	}
	return ExitOK
}

func (e *Env) historyDelete(ctx context.Context, store *history.Store, items []history.Item, words []string, yes bool) int {
	if len(words) == 0 {
		return e.bad("Name the scans to delete: %s history delete 3", e.Program)
	}
	var chosen []history.Item
	seen := map[string]bool{}
	for _, w := range words {
		it, err := findItem(items, w)
		if err != nil {
			return e.fail("History", err)
		}
		if !seen[it.Path] {
			seen[it.Path] = true
			chosen = append(chosen, it)
		}
	}
	if !yes {
		for _, it := range chosen {
			fmt.Fprintf(e.Err, "  %s  %s  %s\n", it.ID, localTime(it.CreatedUTC), it.Verdict)
		}
		fmt.Fprintf(e.Err, "Delete %d saved scan(s)? Type yes: ", len(chosen))
		answer, _ := bufio.NewReader(e.In).ReadString('\n')
		if a := strings.ToLower(strings.TrimSpace(answer)); a != "yes" && a != "y" {
			fmt.Fprintln(e.Err, "Nothing was deleted.")
			return ExitError
		}
	}
	for _, it := range chosen {
		if err := store.Delete(it.Path); err != nil {
			return e.fail("History", err)
		}
		fmt.Fprintf(e.Out, "Deleted %s\n", it.ID)
	}
	return ExitOK
}

func (e *Env) monitor(ctx context.Context, args []string) int {
	fs := e.flags("monitor")
	every := fs.Int("every", 30, "Minutes between two scans, 5 or more")
	count := fs.Int("count", 0, "Stop after this many scans (default: run until Ctrl-C)")
	region := fs.String("region", "ir", "Region profile (ir, cn, ru, tr, af, id, br, global)")
	iface := fs.String("i", "", "Network interface name or source IPv4 to use")
	operator := fs.String("operator", "", "Optional ISP/operator label")
	asJSON := fs.Bool("json", false, "Print one JSON object per line")
	words, err := parseMixed(fs, args)
	if err != nil {
		return usageCode(err)
	}
	if len(words) > 0 {
		return e.bad("Unexpected argument %q.", words[0])
	}
	if *every < 5 {
		return e.bad("Scans must be at least 5 minutes apart.")
	}
	if !*asJSON {
		fmt.Fprintf(e.Err, "A quick scan runs every %d minutes. Press Ctrl-C to stop.\n", *every)
	}
	store := e.store()
	var prev *filternet.Report
	for n := 1; ; n++ {
		sctx, cancel := context.WithTimeout(ctx, 150*time.Second)
		rep, err := e.Scan(sctx, filternet.Options{Lang: "en", Region: *region, InterfaceName: *iface, RedactIP: true, Quick: true, SkipSpeedtest: true, OperatorLabel: *operator})
		cancel()
		if ctx.Err() != nil {
			return ExitOK
		}
		if err != nil {
			fmt.Fprintf(e.Err, "%s  the scan failed: %v\n", time.Now().Format("15:04"), err)
		} else {
			path, sErr := store.Save(rep)
			if sErr != nil {
				fmt.Fprintf(e.Err, "The scan was not added to the history: %v\n", sErr)
			}
			ev, changed := history.Changed(prev, rep, path)
			e.printRun(rep, ev, changed, *asJSON)
			prev = rep
		}
		if *count > 0 && n >= *count {
			if err != nil {
				return ExitError
			}
			return ExitOK
		}
		select {
		case <-ctx.Done():
			return ExitOK
		case <-time.After(time.Duration(*every) * e.Minute):
		}
	}
}

func (e *Env) printRun(rep *filternet.Report, ev history.Event, changed, asJSON bool) {
	if asJSON {
		line := map[string]any{"scan": history.NewItem("", rep)}
		if changed {
			line["change"] = ev
		}
		if err := jsonLine(e.Out, line); err != nil {
			e.fail("Output", err)
		}
		return
	}
	s := rep.Summary
	fmt.Fprintf(e.Out, "%s  %3d/100  %s\n", localTime(rep.GeneratedAtUTC), s.HealthScore, s.RootCauseVerdict)
	if s.TunnelInPath && !changed {
		fmt.Fprintln(e.Out, "    A VPN or proxy is in the path; choose the real interface with -i to watch your ISP.")
	}
	if !changed {
		return
	}
	fmt.Fprintf(e.Out, "    Changed: score %d -> %d, %s -> %s\n", ev.OldScore, ev.NewScore, ev.OldVerdict, ev.NewVerdict)
	for _, l := range []struct {
		label string
		tags  []string
	}{{"New signs", ev.Added}, {"Gone", ev.Cleared}, {"Methods that now work", ev.Gained}, {"Methods that stopped working", ev.Lost}} {
		if len(l.tags) > 0 {
			fmt.Fprintf(e.Out, "    %s: %s\n", l.label, strings.Join(l.tags, ", "))
		}
	}
}

var errNoSecret = errors.New("no password was given")
