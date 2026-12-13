package dotenv

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	for _, k := range []string{"A", "B", "C", "D", "E", "F", "G"} {
		t.Setenv(k, "")
	}
	t.Setenv("G", "env")
	path := filepath.Join(t.TempDir(), ".env")
	content := "\ufeff# comment\n\nA=1\nexport B=2\nC=\"q u o t e d\"\nD='single'\nE=a=b\nF=\"# not stripped\"\nG=file\nnoequals\n=empty\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	n, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if n != 6 {
		t.Errorf("n = %d, want 6", n)
	}
	want := map[string]string{
		"A": "1",
		"B": "2",
		"C": "q u o t e d",
		"D": "single",
		"E": "a=b",
		"F": "# not stripped",
		"G": "env",
	}
	for k, v := range want {
		if got := os.Getenv(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	n, err := Load(filepath.Join(t.TempDir(), "nope"))
	if err != nil || n != 0 {
		t.Fatalf("Load = %d, %v; want 0, nil", n, err)
	}
}
