package cmd

import (
	"fmt"
	"os"
	"riftcheck/internal/bootstrap"
	"riftcheck/internal/models"
	"strings"

	"github.com/spf13/pflag"
)

var cfg = models.DefaultFlagConfig

func defineFlags() {
	pflag.CommandLine.SortFlags = false

	pflag.StringVarP(
		&cfg.Target,
		"target",
		"t",
		cfg.Target,
		"target product name (e.g. nginx)",
	)

	pflag.StringVarP(
		&cfg.Release,
		"release",
		"r",
		cfg.Release,
		"target version (e.g. 1.18.0)",
	)

	pflag.BoolVarP(
		&cfg.Version,
		"version",
		"v",
		cfg.Version,
		"show riftcheck version",
	)

	pflag.DurationVarP(
		&cfg.Timeout,
		"timeout",
		"T",
		cfg.Timeout,
		"connection timeout",
	)

	pflag.BoolVar(
		&cfg.Install,
		"install",
		cfg.Install,
		"install/update riftcheck",
	)
	pflag.BoolVar(
		&cfg.Uninstall,
		"uninstall",
		cfg.Uninstall,
		"uninstall riftcheck",
	)
}

func setupFlagsAndParse() {
	defineFlags()
	pflag.Parse()
}

func checkEarlyExitFlags() {
	if cfg.Version {
		fmt.Println(models.Version)
		os.Exit(0)
	}

	if cfg.Install {
		if err := bootstrap.Install(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	if cfg.Uninstall {
		if err := bootstrap.Uninstall(); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
}

func validateFlags() {
	if cfg.Version || cfg.Install || cfg.Uninstall {
		return
	}

	count := 0
	if strings.TrimSpace(cfg.Target) == "" {
		fmt.Println("missing target please use: --target <<target>>")
		count++
	}
	if strings.TrimSpace(cfg.Release) == "" {
		fmt.Println("missing release please use: --release <<version>>")
		count++
	}
	if count != 0 {
		if count > 1 {
			fmt.Printf("exited with %d errors\n", count)
		} else {
			fmt.Printf("exited with %d error\n", count)
		}
		os.Exit(1)
	}
}
