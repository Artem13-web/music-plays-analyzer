package main

import (
	"os"

	"github.com/Artem13-web/music-plays-analyzer/analyzer/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
