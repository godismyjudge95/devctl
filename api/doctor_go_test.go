package api

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVersionLess(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"1.26.3", "1.27", true},
		{"1.27.1", "1.27", false},
		{"1.27", "1.27", false},
		{"1.27.0", "1.27.1", true},
		{"1.30rc1", "1.27", false},
		{"2.0", "1.99.9", false},
	}
	for _, c := range cases {
		if got := versionLess(c.a, c.b); got != c.want {
			t.Errorf("versionLess(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestGoModGoVersionAndLookPathIn(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module app\n\ngo 1.27\n\ntoolchain go1.27.2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := goModGoVersion(dir); got != "1.27" {
		t.Errorf("goModGoVersion = %q", got)
	}
	if got := goModGoVersion(t.TempDir()); got != "" {
		t.Errorf("no go.mod: %q", got)
	}

	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte("not executable"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := lookPathIn("go", dir+":"+bin); got != filepath.Join(bin, "go") {
		t.Errorf("lookPathIn = %q", got)
	}
	if got := lookPathIn("go", dir); got != "" {
		t.Errorf("lookPathIn with no executable = %q", got)
	}
}
