package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Risyandi/auditverse/internal/findings"
)

func page(title string) Page {
	return Page{
		Report: findings.Report{
			Summary: findings.Summary{Overview: "one issue", Services: []string{"web"}},
			Findings: []findings.Finding{{
				ID:          "AV-001",
				Category:    findings.CategoryEnvLeak,
				Severity:    findings.SeverityHigh,
				Title:       title,
				Service:     "web",
				Files:       []string{"main.go"},
				Evidence:    `os.Getenv("STRIPE_SECRET")`,
				Explanation: "referenced but not declared",
				Remediation: "declare it in .env.example",
			}},
		},
		Meta: Meta{Repo: "example/repo", GeneratedAt: "2026-01-01T00:00:00Z", Model: "subq-savant-1.4", FilesPacked: 4},
	}
}

func TestRender(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, page("Missing STRIPE_SECRET")); err != nil {
		t.Fatalf("Render: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"<!doctype html>", "Missing STRIPE_SECRET", "const DATA =", "example/repo", `data-theme`, `prefers-color-scheme: light`, `"findings": "Temuan"`, `"severity": "keparahan"`, `data-chart="severity"`, `"analytics": "Analitik"`, `"by_category": "Per kategori"`} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q", want)
		}
	}
	for _, bad := range []string{"<script src", "<link", "@import"} {
		if strings.Contains(out, bad) {
			t.Errorf("output contains external asset reference %q", bad)
		}
	}
}

func TestRenderEscapesScript(t *testing.T) {
	var buf bytes.Buffer
	if err := Render(&buf, page(`</script><script>alert(1)</script>`)); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if strings.Contains(buf.String(), "</script><script>") {
		t.Error("raw script-closing sequence leaked into output")
	}
}
