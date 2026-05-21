package models

import "time"

type CVE struct {
	ID               string
	Severity         string
	Score            float64
	Description      string
	Published        time.Time
	AffectedVersions []string
}
