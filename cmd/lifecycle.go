package cmd

import (
	"fmt"
	"os"
	"riftcheck/internal/collector"
	"riftcheck/internal/filter"
	"riftcheck/internal/output"
)

func verifyInstall() {

}

func execute() {
	cves, err := collector.Collect(cfg.Target, cfg.Timeout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	results := filter.Filter(cves, cfg.Release, cfg.Target)

	output.Print(results)
}
