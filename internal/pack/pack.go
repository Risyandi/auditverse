// Package pack walks a repository and flattens it into one prompt-ready string,
// dropping noise (VCS dirs, dependencies, lockfiles, binaries) and capping size.
package pack

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultMaxFileBytes  = 200_000
	defaultMaxTotalBytes = 8_000_000

	// binarySniff is how much of a file is inspected for NUL bytes.
	binarySniff = 8000
)

var excludedDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "dist": true, "build": true,
	"out": true, "target": true, ".venv": true, "venv": true, "__pycache__": true,
	".next": true, ".cache": true, "coverage": true, ".idea": true, ".vscode": true,
}

var lockfiles = map[string]bool{
	"package-lock.json": true, "yarn.lock": true, "pnpm-lock.yaml": true, "bun.lockb": true,
	"go.sum": true, "Cargo.lock": true, "poetry.lock": true, "Pipfile.lock": true,
	"Gemfile.lock": true, "composer.lock": true, "uv.lock": true,
}

var binaryExts = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".ico": true,
	".pdf": true, ".zip": true, ".gz": true, ".tar": true, ".tgz": true, ".rar": true,
	".7z": true, ".exe": true, ".dll": true, ".so": true, ".dylib": true, ".bin": true,
	".woff": true, ".woff2": true, ".ttf": true, ".eot": true, ".mp3": true, ".mp4": true,
	".mov": true, ".avi": true, ".class": true, ".jar": true, ".pyc": true, ".o": true,
	".a": true, ".wasm": true, ".sqlite": true, ".db": true,
}

// Options caps how much of the repo ends up in the prompt. Zero or negative
// values fall back to the defaults.
type Options struct {
	MaxFileBytes  int64
	MaxTotalBytes int64
}

type File struct {
	Path string
	Size int64
}

type Skipped struct {
	Path   string
	Reason string
}

type Result struct {
	Root    string
	Files   []File
	Skipped []Skipped
	Content string
	Bytes   int64
}

// Repo walks root and returns the packed content. Unreadable files are skipped,
// not fatal; a missing root is returned as an error.
func Repo(root string, opts Options) (Result, error) {
	if opts.MaxFileBytes <= 0 {
		opts.MaxFileBytes = defaultMaxFileBytes
	}
	if opts.MaxTotalBytes <= 0 {
		opts.MaxTotalBytes = defaultMaxTotalBytes
	}

	info, err := os.Stat(root)
	if err != nil {
		return Result{}, err
	}
	if !info.IsDir() {
		return Result{}, fmt.Errorf("%s is not a directory", root)
	}

	res := Result{Root: root}
	var buf strings.Builder
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if excludedDirs[d.Name()] {
				res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "excluded dir"})
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if lockfiles[d.Name()] {
			res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "lockfile"})
			return nil
		}
		if binaryExts[strings.ToLower(filepath.Ext(d.Name()))] {
			res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "binary"})
			return nil
		}

		info, statErr := d.Info()
		if statErr != nil {
			res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "unreadable: " + statErr.Error()})
			return nil
		}
		size := info.Size()
		switch {
		case size == 0:
			res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "empty file"})
			return nil
		case size > opts.MaxFileBytes:
			res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "file too large"})
			return nil
		case res.Bytes+size > opts.MaxTotalBytes:
			res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "total size cap"})
			return nil
		}

		data, readErr := os.ReadFile(path)
		if readErr != nil {
			res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "unreadable: " + readErr.Error()})
			return nil
		}
		if isBinary(data) {
			res.Skipped = append(res.Skipped, Skipped{Path: rel, Reason: "binary"})
			return nil
		}

		fmt.Fprintf(&buf, "=== FILE: %s ===\n%s\n\n", rel, data)
		res.Files = append(res.Files, File{Path: rel, Size: size})
		res.Bytes += size
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	res.Content = buf.String()
	return res, nil
}

func isBinary(data []byte) bool {
	if len(data) > binarySniff {
		data = data[:binarySniff]
	}
	return bytes.IndexByte(data, 0) >= 0
}
