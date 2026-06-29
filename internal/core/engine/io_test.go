package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadMergeInputs_MissingFile(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.ts")
	local := filepath.Join(dir, "local.ts")
	master := filepath.Join(dir, "missing.ts")

	if err := os.WriteFile(base, []byte("base"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local, []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}

	_, _, _, err := readMergeInputs(base, local, master)
	if err == nil {
		t.Fatal("expected error for missing master file")
	}
	if got := err.Error(); !strings.Contains(got, "read master file") || !strings.Contains(got, master) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadMergeInputs_OK(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.ts")
	local := filepath.Join(dir, "local.ts")
	master := filepath.Join(dir, "master.ts")

	for _, p := range []string{base, local, master} {
		if err := os.WriteFile(p, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	b, l, m, err := readMergeInputs(base, local, master)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "x" || string(l) != "x" || string(m) != "x" {
		t.Fatalf("unexpected bytes: %q %q %q", b, l, m)
	}
}
