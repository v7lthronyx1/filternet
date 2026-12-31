package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/v7lthronyx1/filternet/pkg/filternet"
	"github.com/v7lthronyx1/filternet/pkg/studio"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:0", "Loopback bind address for Desktop Studio")
	lang := flag.String("lang", "", "UI language, fa or en (default: the last one used)")
	noLaunch := flag.Bool("no-launch", false, "Serve UI without launching desktop window")
	loadReport := flag.String("load-report", "", "Optional FilterNet JSON report to preload")
	verFlag := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *verFlag {
		fmt.Printf("%s Desktop Studio v%s (%s) by %s\n", filternet.AppName, filternet.Version, filternet.Brand, filternet.Author)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := studio.Run(ctx, studio.Options{
		Addr:           *addr,
		Lang:           *lang,
		NoLaunch:       *noLaunch,
		LoadReportPath: *loadReport,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "FilterNet Desktop Error: %v\n", err)
		os.Exit(1)
	}
}
