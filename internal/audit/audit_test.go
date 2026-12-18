package audit

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func tempRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package main\n\nimport \"os\"\n\nfunc main() { _ = os.Getenv(\"DB_HOST\") }\n"
	if err := os.WriteFile(filepath.Join(dir, "app", "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunDryRun(t *testing.T) {
	repo := tempRepo(t)
	promptOut := filepath.Join(t.TempDir(), "prompt.txt")

	err := Run(context.Background(), Options{Repo: repo, DryRun: true, PromptOut: promptOut})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	data, err := os.ReadFile(promptOut)
	if err != nil {
		t.Fatalf("read prompt: %v", err)
	}
	for _, want := range []string{"=== FILE: app/main.go ===", "senior security and configuration auditor"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("prompt missing %q", want)
		}
	}
}

func TestRunEndToEnd(t *testing.T) {
	t.Setenv("SUBQ_API_KEY", "test-key")
	repo := tempRepo(t)

	var calls atomic.Int32
	completion := `{"choices":[{"message":{"role":"assistant","content":"{\"summary\":{\"overview\":\"one issue\",\"services\":[\"app\"]},\"findings\":[{\"id\":\"AV-001\",\"category\":\"env_leak\",\"severity\":\"high\",\"title\":\"Missing STRIPE_SECRET\",\"service\":\"app\",\"files\":[\"app/main.go\"],\"evidence\":\"os.Getenv(\\\"STRIPE_SECRET\\\")\",\"explanation\":\"referenced but absent from .env.example\",\"remediation\":\"add STRIPE_SECRET to .env.example\"}]}"},"finish_reason":"stop"}],"usage":{"prompt_tokens":100,"completion_tokens":40}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, completion)
	}))
	defer srv.Close()

	out := filepath.Join(t.TempDir(), "report.html")
	err := Run(context.Background(), Options{
		Repo:            repo,
		Out:             out,
		Model:           "subq-savant-1.4",
		APIURL:          srv.URL + "/v1",
		MaxTokens:       32000,
		ReasoningEffort: "high",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	if !strings.Contains(string(data), "Missing STRIPE_SECRET") {
		t.Error("report missing finding title")
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("server calls = %d, want 1", got)
	}
}

func TestRunReadsDotEnv(t *testing.T) {
	t.Setenv("SUBQ_API_KEY", "")
	repo := tempRepo(t)
	if err := os.WriteFile(filepath.Join(repo, ".env"), []byte("SUBQ_API_KEY=from-dotenv\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertAuthKey(t, "Bearer from-dotenv", repo)
}

func TestRunEnvBeatsDotEnv(t *testing.T) {
	t.Setenv("SUBQ_API_KEY", "from-env")
	repo := tempRepo(t)
	if err := os.WriteFile(filepath.Join(repo, ".env"), []byte("SUBQ_API_KEY=from-dotenv\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertAuthKey(t, "Bearer from-env", repo)
}

// assertAuthKey runs one audit against a fake server and checks the auth header.
func assertAuthKey(t *testing.T, wantAuth, repo string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != wantAuth {
			t.Errorf("Authorization = %q, want %q", got, wantAuth)
		}
		io.WriteString(w, `{"choices":[{"message":{"content":"{\"summary\":{\"overview\":\"ok\",\"services\":[]},\"findings\":[]}"}}],"usage":{}}`)
	}))
	defer srv.Close()

	err := Run(context.Background(), Options{
		Repo:      repo,
		Out:       filepath.Join(t.TempDir(), "report.html"),
		APIURL:    srv.URL + "/v1",
		MaxTokens: 1000,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func TestRunInvalidReasoning(t *testing.T) {
	err := Run(context.Background(), Options{Repo: tempRepo(t), ReasoningEffort: "medium"})
	if err == nil || !strings.Contains(err.Error(), "invalid reasoning effort") {
		t.Fatalf("err = %v, want invalid reasoning effort", err)
	}
}
