package report

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// PDF renders htmlPath to a PDF at pdfPath with a headless Chrome or Edge
// browser: no Go PDF dependency, the browser does the layout and printing.
func PDF(ctx context.Context, htmlPath, pdfPath string) error {
	browser, err := browserPath()
	if err != nil {
		return err
	}
	htmlAbs, err := filepath.Abs(htmlPath)
	if err != nil {
		return fmt.Errorf("pdf: %w", err)
	}
	pdfAbs, err := filepath.Abs(pdfPath)
	if err != nil {
		return fmt.Errorf("pdf: %w", err)
	}
	// Windows drive letters become file:///C:/...
	page := url.URL{Scheme: "file", Path: filepath.ToSlash(htmlAbs)}

	cmd := exec.CommandContext(ctx, browser,
		"--headless",
		"--disable-gpu",
		"--no-first-run",
		"--no-pdf-header-footer",
		"--print-to-pdf="+pdfAbs,
		page.String(),
	)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		os.Remove(pdfAbs) // never leave a half-written PDF behind
		return fmt.Errorf("pdf: %s: %w: %s", filepath.Base(browser), err, strings.TrimSpace(output.String()))
	}
	return nil
}

// browserCandidates lists the browser executables to try, in order.
// AUDITVERSE_BROWSER wins when set; a var so tests can exercise "nothing installed".
var browserCandidates = func() []string {
	var candidates []string
	if p := os.Getenv("AUDITVERSE_BROWSER"); p != "" {
		candidates = append(candidates, p)
	}
	join := func(base, rel string) string {
		if base == "" {
			return ""
		}
		return filepath.Join(base, filepath.FromSlash(rel))
	}
	switch runtime.GOOS {
	case "windows":
		candidates = append(candidates,
			join(os.Getenv("ProgramFiles"), "Google/Chrome/Application/chrome.exe"),
			join(os.Getenv("ProgramFiles(x86)"), "Google/Chrome/Application/chrome.exe"),
			join(os.Getenv("LocalAppData"), "Google/Chrome/Application/chrome.exe"),
			join(os.Getenv("ProgramFiles(x86)"), "Microsoft/Edge/Application/msedge.exe"),
			join(os.Getenv("ProgramFiles"), "Microsoft/Edge/Application/msedge.exe"),
		)
	case "darwin":
		candidates = append(candidates,
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		)
	}
	return candidates
}

// browserPath returns the first installed Chrome or Edge executable.
func browserPath() (string, error) {
	for _, c := range browserCandidates() {
		if isFile(c) {
			return c, nil
		}
	}
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge"} {
		if p, err := exec.LookPath(name); err == nil {
			return p, nil
		}
	}
	return "", errors.New("pdf: no Chrome or Edge found (set AUDITVERSE_BROWSER to a browser executable)")
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
