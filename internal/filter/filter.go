package filter

import (
	"riftcheck/internal/models"
	"strings"

	"github.com/Masterminds/semver/v3"
)

func Filter(cves []models.CVE, release string, product string) []models.CVE {
	target, err := semver.NewVersion(release)
	if err != nil {
		return nil
	}

	var out []models.CVE
	for _, cve := range cves {
		matched := matchingAffectedVersions(cve.AffectedVersions, target, product)
		if len(matched) == 0 {
			continue
		}

		cve.AffectedVersions = matched
		out = append(out, cve)
	}

	return out
}

func matchingAffectedVersions(affectedVersions []string, target *semver.Version, product string) []string {
	var matched []string

	for _, entry := range affectedVersions {
		if matchEntry(entry, target, product) {
			matched = append(matched, entry)
		}
	}

	return matched
}
func cpeMatchesProduct(entry string, product string) bool {
	if !strings.HasPrefix(entry, "cpe:") {
		return true
	}

	parts := strings.Split(entry, ":")
	if len(parts) <= 4 {
		return false
	}

	cpeVendor := strings.ToLower(parts[3])
	cpeProduct := strings.ToLower(parts[4])
	p := strings.ToLower(product)

	return cpeProduct == p || cpeVendor == p
}

func matchEntry(entry string, target *semver.Version, product string) bool {
	if !cpeMatchesProduct(entry, product) {
		return false
	}

	constraints := extractConstraints(entry)
	if constraints != "" {
		if c, err := semver.NewConstraint(constraints); err == nil {
			return c.Check(target)
		}
	}

	if strings.HasPrefix(entry, "cpe:") {
		parts := strings.Split(entry, ":")
		if len(parts) > 5 && parts[5] != "*" && parts[5] != "-" {
			if v, err := semver.NewVersion(parts[5]); err == nil {
				return v.Equal(target)
			}
		}
	}

	return false
}

func extractConstraints(entry string) string {
	var parts []string
	for _, token := range strings.Fields(entry) {
		if strings.HasPrefix(token, ">=") ||
			strings.HasPrefix(token, "<=") ||
			strings.HasPrefix(token, ">") ||
			strings.HasPrefix(token, "<") {
			parts = append(parts, token)
		}
	}
	return strings.Join(parts, ", ")
}
