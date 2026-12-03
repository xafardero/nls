package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"nls/internal/app"
	"nls/internal/progress"
	"nls/internal/scanner"
)

var version = "dev"

func parseArgs(arguments []string) (showVersion bool, cidr string, err error) {
	fs := flag.NewFlagSet("nls", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	versionFlag := fs.Bool("version", false, "print version and exit")
	vFlag := fs.Bool("v", false, "print version and exit")
	if err := fs.Parse(arguments); err != nil {
		return false, "", err
	}
	if fs.NArg() > 1 {
		return false, "", fmt.Errorf("expected one CIDR argument, got %d", fs.NArg())
	}
	if fs.NArg() == 1 {
		cidr = fs.Arg(0)
	}
	return *versionFlag || *vFlag, cidr, nil
}

func run() error {
	showVersion, cidr, err := parseArgs(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		if _, err := fmt.Fprintln(os.Stdout, "Usage: nls [--version|-v] <CIDR>"); err != nil {
			return err
		}
		return nil
	}
	if err != nil {
		return err
	}

	if showVersion {
		fmt.Printf("nls %s\n", version)
		return nil
	}

	config := app.DefaultConfig()
	config.CIDR = cidr

	nmapScanner := scanner.NewNmapScanner(progress.NewSpinner())

	application := app.New(config, nmapScanner)

	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	return application.Run(ctx)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
