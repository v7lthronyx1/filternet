package main

import (
	"os"

	"github.com/v7lthronyx1/filternet/pkg/cli"
)

func main() {
	os.Exit(cli.Main("filternet-go", os.Args[1:]))
}
