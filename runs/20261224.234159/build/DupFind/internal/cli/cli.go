// Package cli parses and validates the dupfind command line.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

// Exit codes returned by Run.
const (
	exitOK     = 0
	exitTarget = 1
	exitUsage  = 2
)

const usageLine = "dupfind [--summary] [--min-size <bytes>] <directory>"

var (
	errUsage  = errors.New("usage")
	errTarget = errors.New("target")
)

// Options is a validated invocation. Dir is the absolute path of the examined directory.
type Options struct {
	Summary bool
	MinSize int64
	Dir     string
}

// Run validates args and, for a valid invocation, writes the CSV listing or summary to stdout and
// returns 0. A usage error returns 2 and a target or operational error returns 1; each writes
// exactly one diagnostic line to stderr and nothing to stdout.
func Run(args []string, stdout, stderr io.Writer) int {
	opts, err := parse(args)
	if err != nil {
		fmt.Fprintln(stderr, "dupfind: "+err.Error())
		if errors.Is(err, errTarget) {
			return exitTarget
		}
		return exitUsage
	}
	if err := execute(opts, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, "dupfind: "+err.Error())
		return exitTarget
	}
	return exitOK
}

// parse reads options that precede the single directory argument and validates them.
func parse(args []string) (Options, error) {
	fs := flag.NewFlagSet("dupfind", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	summary := fs.Bool("summary", false, "")
	minSize := fs.String("min-size", "1", "")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return Options{}, usageError(usageLine)
		}
		return Options{}, usageError(err.Error())
	}
	if fs.NArg() != 1 {
		return Options{}, usageError(fmt.Sprintf("exactly one directory argument is required, got %d", fs.NArg()))
	}
	size, err := strconv.ParseInt(*minSize, 10, 64)
	if err != nil || size <= 0 {
		return Options{}, usageError(fmt.Sprintf("--min-size must be a positive integer, got %q", *minSize))
	}
	dir, err := resolveDir(fs.Arg(0))
	if err != nil {
		return Options{}, err
	}
	return Options{Summary: *summary, MinSize: size, Dir: dir}, nil
}

// resolveDir converts the directory argument to an absolute path and confirms it is a directory.
// Symbolic links are followed.
func resolveDir(arg string) (string, error) {
	if arg == "" {
		return "", targetError("directory argument is empty")
	}
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", targetError(fmt.Sprintf("cannot resolve %q: %v", arg, err))
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", targetError(fmt.Sprintf("cannot access %q: %v", arg, err))
	}
	if !info.IsDir() {
		return "", targetError(fmt.Sprintf("%q is not a directory", arg))
	}
	return abs, nil
}

func usageError(msg string) error {
	return fmt.Errorf("%w: %s", errUsage, msg)
}

func targetError(msg string) error {
	return fmt.Errorf("%w: %s", errTarget, msg)
}
