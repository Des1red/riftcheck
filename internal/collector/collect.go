package collector

import (
	"encoding/json"
	"fmt"
	"net/url"
	"riftcheck/internal/httpcore"
	"riftcheck/internal/models"
	"strings"
	"time"
)

const nvdBaseURL = "https://services.nvd.nist.gov/rest/json/cves/2.0"

// NVD response structs — internal to collector

type nvdResponse struct {
	Vulnerabilities []nvdVulnerability `json:"vulnerabilities"`
}

type nvdVulnerability struct {
	CVE nvdCVE `json:"cve"`
}

type nvdCVE struct {
	ID             string           `json:"id"`
	Published      string           `json:"published"`
	Descriptions   []nvdDescription `json:"descriptions"`
	Metrics        nvdMetrics       `json:"metrics"`
	Configurations []nvdConfig      `json:"configurations"`
}

type nvdDescription struct {
	Lang  string `json:"lang"`
	Value string `json:"value"`
}

type nvdMetrics struct {
	CVSSv31 []nvdCVSSMetric `json:"cvssMetricV31"`
	CVSSv30 []nvdCVSSMetric `json:"cvssMetricV30"`
	CVSSv2  []nvdCVSSMetric `json:"cvssMetricV2"`
}

type nvdCVSSMetric struct {
	CVSSData     nvdCVSSData `json:"cvssData"`
	BaseSeverity string      `json:"baseSeverity"`
}

type nvdCVSSData struct {
	BaseScore    float64 `json:"baseScore"`
	BaseSeverity string  `json:"baseSeverity"`
}

type nvdConfig struct {
	Nodes []nvdNode `json:"nodes"`
}

type nvdNode struct {
	CPEMatch []nvdCPEMatch `json:"cpeMatch"`
}

type nvdCPEMatch struct {
	Vulnerable            bool   `json:"vulnerable"`
	Criteria              string `json:"criteria"`
	VersionStartIncluding string `json:"versionStartIncluding"`
	VersionStartExcluding string `json:"versionStartExcluding"`
	VersionEndExcluding   string `json:"versionEndExcluding"`
	VersionEndIncluding   string `json:"versionEndIncluding"`
}

func Collect(target string, timeout time.Duration) ([]models.CVE, error) {
	client := httpcore.New(timeout)

	endpoint := fmt.Sprintf("%s?keywordSearch=%s", nvdBaseURL, url.QueryEscape(target))
	body, err := client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("collector: fetch failed: %w", err)
	}

	var nvd nvdResponse
	if err := json.Unmarshal(body, &nvd); err != nil {
		return nil, fmt.Errorf("collector: parse failed: %w", err)
	}

	return mapCVEs(nvd), nil
}

func mapCVEs(nvd nvdResponse) []models.CVE {
	out := make([]models.CVE, 0, len(nvd.Vulnerabilities))

	for _, v := range nvd.Vulnerabilities {
		cve := v.CVE

		published := parsePublished(cve.Published)
		description := ""
		for _, d := range cve.Descriptions {
			if d.Lang == "en" {
				description = d.Value
				break
			}
		}

		score, severity := extractMetrics(cve.Metrics)
		affected := extractAffectedVersions(cve.Configurations)

		out = append(out, models.CVE{
			ID:               cve.ID,
			Severity:         severity,
			Score:            score,
			Description:      description,
			Published:        published,
			AffectedVersions: affected,
		})
	}

	return out
}

func parsePublished(value string) time.Time {
	published, err := time.Parse("2006-01-02T15:04:05.000", value)
	if err == nil {
		return published
	}

	published, err = time.Parse(time.RFC3339, value)
	if err == nil {
		return published
	}

	return time.Time{}
}

func extractMetrics(m nvdMetrics) (float64, string) {
	if len(m.CVSSv31) > 0 {
		d := m.CVSSv31[0]
		return d.CVSSData.BaseScore, firstNonEmpty(d.CVSSData.BaseSeverity, d.BaseSeverity)
	}
	if len(m.CVSSv30) > 0 {
		d := m.CVSSv30[0]
		return d.CVSSData.BaseScore, firstNonEmpty(d.CVSSData.BaseSeverity, d.BaseSeverity)
	}
	if len(m.CVSSv2) > 0 {
		d := m.CVSSv2[0]
		return d.CVSSData.BaseScore, firstNonEmpty(d.BaseSeverity, d.CVSSData.BaseSeverity)
	}
	return 0, "UNKNOWN"
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	if b != "" {
		return b
	}
	return "UNKNOWN"
}

func extractAffectedVersions(configs []nvdConfig) []string {
	var versions []string

	for _, cfg := range configs {
		for _, node := range cfg.Nodes {
			for _, match := range node.CPEMatch {
				if !match.Vulnerable {
					continue
				}

				var parts []string

				if match.Criteria != "" {
					parts = append(parts, match.Criteria)
				}

				if match.VersionStartIncluding != "" {
					parts = append(parts, ">="+match.VersionStartIncluding)
				}
				if match.VersionStartExcluding != "" {
					parts = append(parts, ">"+match.VersionStartExcluding)
				}
				if match.VersionEndIncluding != "" {
					parts = append(parts, "<="+match.VersionEndIncluding)
				}
				if match.VersionEndExcluding != "" {
					parts = append(parts, "<"+match.VersionEndExcluding)
				}

				if len(parts) > 0 {
					versions = append(versions, strings.Join(parts, " "))
				}
			}
		}
	}

	return versions
}
