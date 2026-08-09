//go:build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func fixtureDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	abs, err := filepath.Abs(filepath.Join(filepath.Dir(file), "..", "fixtures", "simple"))
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func TestCLI_BlackBoxOffline(t *testing.T) {
	fx := fixtureDir(t)
	work := t.TempDir()
	binDir := t.TempDir()
	debounceDir := t.TempDir()

	base := filepath.Join(work, "base.ts")
	local := filepath.Join(work, "local.ts")
	master := filepath.Join(work, "master.ts")
	for _, name := range []string{"base.ts", "local.ts", "master.ts"} {
		data, err := os.ReadFile(filepath.Join(fx, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(work, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}

	conflictPath := filepath.Join(fx, "conflict.ts")
	script := filepath.Join(binDir, "mergiraf")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ncat \"$ASYNC_MERGE_E2E_CONFLICT\"\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}

	wantBody, err := os.ReadFile(filepath.Join(fx, "want.ts"))
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{
					"role":    "assistant",
					"content": "return \"hi \" + name;",
				}},
			},
		})
	}))
	defer srv.Close()

	binary := filepath.Join(work, "async-merge")
	build := exec.Command("go", "build", "-o", binary, "./cmd/async-merge")
	build.Dir = repoRoot(t)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}

	cmd := exec.Command(binary, base, local, master)
	cmd.Env = append(os.Environ(),
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GROQ_API_KEY=test-key",
		"GROQ_ENDPOINT="+srv.URL,
		"ASYNC_MERGE_DEBOUNCE_DIR="+debounceDir,
		"ASYNC_MERGE_E2E_CONFLICT="+conflictPath,
	)
	// Unset OLLAMA so fallback won't hang if groq fails.
	cmd.Env = append(cmd.Env, "OLLAMA_ENDPOINT=http://127.0.0.1:1")

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("cli failed: %v\n%s", err, out)
	}

	got, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != strings.TrimSpace(string(wantBody)) {
		t.Fatalf("merged local mismatch\ngot:\n%s\nwant:\n%s\ncli:\n%s", got, wantBody, out)
	}
}
