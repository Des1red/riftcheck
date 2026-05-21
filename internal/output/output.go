package output

import (
	"fmt"
	"riftcheck/internal/models"
	"strings"
)

const (
	reset  = "\033[0m"
	red    = "\033[31m"
	yellow = "\033[33m"
	orange = "\033[38;5;214m"
	green  = "\033[32m"
	bold   = "\033[1m"
	gray   = "\033[90m"
)

func severityColor(severity string) string {
	switch strings.ToUpper(severity) {
	case "CRITICAL":
		return red
	case "HIGH":
		return orange
	case "MEDIUM":
		return yellow
	case "LOW":
		return green
	default:
		return gray
	}
}

func scoreColor(score float64) string {
	switch {
	case score >= 9.0:
		return red
	case score >= 7.0:
		return orange
	case score >= 4.0:
		return yellow
	default:
		return green
	}
}

func Print(cves []models.CVE) {
	if len(cves) == 0 {
		fmt.Println("no CVEs found for the given target and release")
		return
	}

	fmt.Printf("found %d CVE(s)\n\n", len(cves))

	for _, cve := range cves {
		fmt.Println(strings.Repeat("-", 50))

		sc := severityColor(cve.Severity)
		nc := scoreColor(cve.Score)

		fmt.Printf("ID        : %s%s%s%s\n", bold, sc, cve.ID, reset)
		fmt.Printf("Severity  : %s%s%s\n", sc, cve.Severity, reset)
		fmt.Printf("Score     : %s%.1f%s\n", nc, cve.Score, reset)
		fmt.Printf("Published : %s\n", cve.Published.Format("2006-01-02"))
		fmt.Printf("Affected  : %s%s%s\n", red, strings.Join(cve.AffectedVersions, " | "), reset)
		fmt.Printf("Desc      : %s\n", cve.Description)
	}

	fmt.Println(strings.Repeat("-", 50))
}
