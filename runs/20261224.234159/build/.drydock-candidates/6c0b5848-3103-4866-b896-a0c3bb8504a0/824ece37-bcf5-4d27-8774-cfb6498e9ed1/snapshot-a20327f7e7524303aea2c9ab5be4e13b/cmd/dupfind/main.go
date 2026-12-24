// Command dupfind reports duplicate regular files under a directory.
package main

import (
	"os"

	"dupfind/internal/cli"
	"dupfind/internal/environment"
)

func main() {
	if !environment.Report(os.Stderr, nil, nil) {
		os.Exit(1)
	}
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
