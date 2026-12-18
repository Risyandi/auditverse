package pack

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRepoFiltersNoise(t *testing.T) {
	res, err := Repo(filepath.Join("testdata", "sample-repo"), Options{})
	if err != nil {
		t.Fatalf("Repo: %v", err)
	}
	var got []string
	for _, f := range res.Files {
		got = append(got, f.Path)
	}
	want := []string{".env.example", "docker-compose.yml", "main.go", "nginx.conf"}
	if !slices.Equal(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
	if !strings.Contains(res.Content, "=== FILE: docker-compose.yml ===") {
		t.Error("content missing docker-compose header")
	}
	reasons := map[string]string{}
	for _, s := range res.Skipped {
		reasons[s.Path] = s.Reason
	}
	for path, want := range map[string]string{
		"blob.bin":          "binary",
		"node_modules":      "excluded dir",
		"package-lock.json": "lockfile",
		"vendor":            "excluded dir",
	} {
		if reasons[path] != want {
			t.Errorf("skipped[%q] = %q, want %q", path, reasons[path], want)
		}
	}
}

func TestRepoSkipsBinaryContent(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "weird.txt"), []byte("abc\x00def"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ok.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Repo(dir, Options{})
	if err != nil {
		t.Fatalf("Repo: %v", err)
	}
	if len(res.Files) != 1 || res.Files[0].Path != "ok.txt" {
		t.Fatalf("files = %v, want [ok.txt]", res.Files)
	}
	if len(res.Skipped) != 1 || res.Skipped[0].Path != "weird.txt" || res.Skipped[0].Reason != "binary" {
		t.Fatalf("skipped = %v, want weird.txt binary", res.Skipped)
	}
}

func TestRepoRejectsNonDirectory(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "main.go")
	if err := os.WriteFile(file, []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Repo(file, Options{})
	if err == nil || !strings.Contains(err.Error(), "is not a directory") {
		t.Fatalf("Repo(file) err = %v, want is not a directory", err)
	}
	if _, err := Repo(filepath.Join(dir, "missing"), Options{}); err == nil {
		t.Fatal("Repo(missing) = nil error, want one")
	}
}

func TestRepoMaxFileBytes(t *testing.T) {
	res, err := Repo(filepath.Join("testdata", "sample-repo"), Options{MaxFileBytes: 1, MaxTotalBytes: 1 << 30})
	if err != nil {
		t.Fatalf("Repo: %v", err)
	}
	if len(res.Files) != 0 {
		t.Fatalf("files = %v, want none", res.Files)
	}
	for _, s := range res.Skipped {
		switch s.Reason {
		case "file too large", "excluded dir", "lockfile", "binary":
		default:
			t.Errorf("%s: unexpected reason %q", s.Path, s.Reason)
		}
	}
}

func TestRepoTotalCap(t *testing.T) {
	res, err := Repo(filepath.Join("testdata", "sample-repo"), Options{MaxTotalBytes: 1})
	if err != nil {
		t.Fatalf("Repo: %v", err)
	}
	if len(res.Files) != 0 {
		t.Fatalf("files = %v, want none", res.Files)
	}
	var capped bool
	for _, s := range res.Skipped {
		if s.Reason == "total size cap" {
			capped = true
		}
	}
	if !capped {
		t.Errorf("skipped = %v, want a total size cap entry", res.Skipped)
	}
}
