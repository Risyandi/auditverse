// Package findings holds the model-output contract: the report types, their
// validation, and the strict JSON Schema sent to the model.
package findings

import (
	"encoding/json"
	"errors"
	"fmt"
)

const (
	SeverityCritical = "critical"
	SeverityHigh     = "high"
	SeverityMedium   = "medium"
	SeverityLow      = "low"

	CategoryEnvLeak       = "env_leak"
	CategoryPortMismatch  = "port_mismatch"
	CategorySecretDefault = "secret_default"
	CategoryConfigDrift   = "config_drift"
	CategoryOther         = "other"
)

// Severities and Categories are the allowed enum values, in display order.
var (
	Severities = []string{SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow}
	Categories = []string{
		CategoryEnvLeak, CategoryPortMismatch, CategorySecretDefault, CategoryConfigDrift, CategoryOther,
	}
)

type Summary struct {
	Overview string   `json:"overview"`
	Services []string `json:"services"`
}

type Finding struct {
	ID          string   `json:"id"`
	Category    string   `json:"category"`
	Severity    string   `json:"severity"`
	Title       string   `json:"title"`
	Service     string   `json:"service"`
	Files       []string `json:"files"`
	Evidence    string   `json:"evidence"`
	Explanation string   `json:"explanation"`
	Remediation string   `json:"remediation"`
}

type Report struct {
	Summary  Summary   `json:"summary"`
	Findings []Finding `json:"findings"`
}

// Parse decodes the model's JSON reply and validates it.
func Parse(content string) (Report, error) {
	var r Report
	if err := json.Unmarshal([]byte(content), &r); err != nil {
		return Report{}, fmt.Errorf("findings: invalid model output: %w", err)
	}
	if err := r.Validate(); err != nil {
		return Report{}, fmt.Errorf("findings: invalid model output: %w", err)
	}
	return r, nil
}

// Validate reports every problem it finds, not just the first.
func (r Report) Validate() error {
	var errs []error
	seen := make(map[string]bool, len(r.Findings))
	for _, f := range r.Findings {
		if f.ID == "" {
			errs = append(errs, fmt.Errorf("finding %q: empty id", f.ID))
		} else if seen[f.ID] {
			errs = append(errs, fmt.Errorf("finding %q: duplicate id", f.ID))
		}
		seen[f.ID] = true

		if !contains(Severities, f.Severity) {
			errs = append(errs, fmt.Errorf("finding %q: invalid severity %q", f.ID, f.Severity))
		}
		if !contains(Categories, f.Category) {
			errs = append(errs, fmt.Errorf("finding %q: invalid category %q", f.ID, f.Category))
		}
		if f.Title == "" {
			errs = append(errs, fmt.Errorf("finding %q: empty title", f.ID))
		}
	}
	return errors.Join(errs...)
}

// CountBySeverity always returns all four severities, zero when absent.
func (r Report) CountBySeverity() map[string]int {
	counts := make(map[string]int, len(Severities))
	for _, s := range Severities {
		counts[s] = 0
	}
	for _, f := range r.Findings {
		counts[f.Severity]++
	}
	return counts
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
