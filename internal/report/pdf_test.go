package report

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBrowserPathEnv(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "chrome.exe")
	if err := os.WriteFile(fake, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AUDITVERSE_BROWSER", fake)
	got, err := browserPath()
	if err != nil {
		t.Fatalf("browserPath: %v", err)
	}
	if got != fake {
		t.Errorf("browserPath = %q, want %q", got, fake)
	}
}

func TestPDFNoBrowser(t *testing.T) {
	saved := browserCandidates
	browserCandidates = func() []string { return nil }
	t.Cleanup(func() { browserCandidates = saved })
	t.Setenv("PATH", t.TempDir())
	err := PDF(context.Background(), "report.html", filepath.Join(t.TempDir(), "report.pdf"))
	if err == nil || !strings.Contains(err.Error(), "no Chrome or Edge found") {
		t.Fatalf("err = %v, want no Chrome or Edge found", err)
	}
}

func TestPDF(t *testing.T) {
	if _, err := browserPath(); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	html := filepath.Join(dir, "report.html")
	if err := os.WriteFile(html, []byte("<!doctype html><h1>auditverse</h1><p>one finding</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	pdf := filepath.Join(dir, "report.pdf")
	if err := PDF(context.Background(), html, pdf); err != nil {
		t.Fatalf("PDF: %v", err)
	}
	data, err := os.ReadFile(pdf)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Errorf("output does not start with %%PDF-: %q", data[:min(len(data), 8)])
	}
	if len(data) < 1000 {
		t.Errorf("output is %d bytes, want a real PDF", len(data))
	}
}
