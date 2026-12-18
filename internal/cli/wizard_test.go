package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestRepoDirs(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b", "c"} {
		if strings.Contains(name, ".") {
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := RepoDirs(dir), []string{"b", "c"}; !reflect.DeepEqual(got, want) {
		t.Errorf("RepoDirs(%s) = %v, want %v", dir, got, want)
	}
	if got := RepoDirs(filepath.Join(dir, "missing")); got != nil {
		t.Errorf("RepoDirs(missing) = %v, want nil", got)
	}
}

// suggestionRoot builds alpha, beta, .hidden, node_modules and vendor dirs.
func suggestionRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"alpha", "beta", ".hidden", "node_modules", "vendor"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestDirsIn(t *testing.T) {
	root := suggestionRoot(t)
	if got, want := dirsIn(root), []string{"alpha", "beta"}; !reflect.DeepEqual(got, want) {
		t.Errorf("dirsIn = %v, want %v", got, want)
	}
	if got := dirsIn(filepath.Join(root, "missing")); got != nil {
		t.Errorf("dirsIn(missing) = %v, want nil", got)
	}
}

func TestPathSuggestions(t *testing.T) {
	root := suggestionRoot(t)
	sep := string(os.PathSeparator)
	if got, want := pathSuggestions(filepath.Join(root, "al")), []string{filepath.Join(root, "alpha") + sep}; !reflect.DeepEqual(got, want) {
		t.Errorf("pathSuggestions(al) = %v, want %v", got, want)
	}
	want := []string{filepath.Join(root, "alpha") + sep, filepath.Join(root, "beta") + sep}
	if got := pathSuggestions(root + sep); !reflect.DeepEqual(got, want) {
		t.Errorf("pathSuggestions(root/) = %v, want %v", got, want)
	}
	if got := pathSuggestions(""); got != nil {
		t.Errorf("pathSuggestions(\"\") = %v, want nil", got)
	}
}

func TestResolveRepo(t *testing.T) {
	for in, want := range map[string]string{
		"":           ".",
		"@":          ".",
		"@a/b":       "a/b",
		"plain/path": "plain/path",
	} {
		if got := resolveRepo(in); got != want {
			t.Errorf("resolveRepo(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSaveAPIKey(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	if err := os.WriteFile(envPath, []byte("SUBQ_API_KEY=old\nOTHER=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SUBQ_API_KEY", "old")

	if err := saveAPIKey(dir, "new"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	var keyLines int
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case strings.HasPrefix(line, "SUBQ_API_KEY="):
			keyLines++
			if line != "SUBQ_API_KEY=new" {
				t.Errorf("key line = %q, want SUBQ_API_KEY=new", line)
			}
		case line == "OTHER=1":
			// kept
		}
	}
	if keyLines != 1 {
		t.Errorf("found %d SUBQ_API_KEY lines, want 1:\n%s", keyLines, data)
	}
	if !strings.Contains(string(data), "OTHER=1") {
		t.Errorf("OTHER=1 was dropped:\n%s", data)
	}
	if got := os.Getenv("SUBQ_API_KEY"); got != "new" {
		t.Errorf("SUBQ_API_KEY = %q, want new", got)
	}
}

func TestSaveAPIKeyCreatesFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SUBQ_API_KEY", "")
	if err := saveAPIKey(dir, "k"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.TrimSpace(string(data)), "SUBQ_API_KEY=k"; got != want {
		t.Errorf(".env = %q, want %q", got, want)
	}
}
