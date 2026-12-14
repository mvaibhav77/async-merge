package integration_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"async-merge/internal/core/ai"
	"async-merge/internal/core/ai/agent"
	"async-merge/internal/core/engine"
)

func fixtureDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	// test/integration -> test/fixtures/simple
	dir := filepath.Join(filepath.Dir(file), "..", "fixtures", "simple")
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func copyFixture(t *testing.T, src, dst string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatalf("read %s: %v", src, err)
	}
	if err := os.WriteFile(dst, data, 0644); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
}

func TestRunWith_OfflineSingleConflict(t *testing.T) {
	fix := fixtureDir(t)
	work := t.TempDir()

	base := filepath.Join(work, "base.ts")
	local := filepath.Join(work, "local.ts")
	master := filepath.Join(work, "master.ts")
	copyFixture(t, filepath.Join(fix, "base.ts"), base)
	copyFixture(t, filepath.Join(fix, "local.ts"), local)
	copyFixture(t, filepath.Join(fix, "master.ts"), master)

	conflict, err := os.ReadFile(filepath.Join(fix, "conflict.ts"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(fix, "want.ts"))
	if err != nil {
		t.Fatal(err)
	}

	resolver := ai.ResolveFunc(func(prompt string) (string, error) {
		if !strings.Contains(prompt, "CONFLICT BLOCK") {
			t.Error("expected chunk prompt to mention conflict block")
		}
		// Surgical replacement: only the conflicting body line(s).
		return `return "hi " + name;`, nil
	})

	err = engine.RunWith([]string{base, local, master}, engine.Options{
		Resolver:     resolver,
		SkipDebounce: true,
		StructuralMerge: func(_, _, _ string) ([]byte, error) {
			return conflict, errors.New("simulated structural conflict")
		},
	})
	if err != nil {
		t.Fatalf("RunWith: %v", err)
	}

	got, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != strings.TrimSpace(string(want)) {
		t.Fatalf("merged local mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunWith_AgentMode_ScriptedModel(t *testing.T) {
	fx := fixtureDir(t)
	work := t.TempDir()

	base := filepath.Join(work, "base.ts")
	local := filepath.Join(work, "local.ts")
	master := filepath.Join(work, "master.ts")
	copyFixture(t, filepath.Join(fx, "base.ts"), base)
	copyFixture(t, filepath.Join(fx, "local.ts"), local)
	copyFixture(t, filepath.Join(fx, "master.ts"), master)

	conflict, err := os.ReadFile(filepath.Join(fx, "conflict.ts"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(fx, "want.ts"))
	if err != nil {
		t.Fatal(err)
	}

	model := agent.NewScriptedModel(
		agent.StepResult{Content: `return "hi " + name;`},
	)

	err = engine.RunWith([]string{base, local, master}, engine.Options{
		SkipDebounce: true,
		UseAgent:     true,
		AgentModel:   model,
		Resolver: ai.ResolveFunc(func(string) (string, error) {
			t.Fatal("one-shot Resolver should not run in agent mode with AgentModel set")
			return "", errors.New("unreachable")
		}),
		StructuralMerge: func(_, _, _ string) ([]byte, error) {
			return conflict, errors.New("simulated structural conflict")
		},
	})
	if err != nil {
		t.Fatalf("RunWith: %v", err)
	}

	got, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != strings.TrimSpace(string(want)) {
		t.Fatalf("merged local mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunWith_LLMFailure_NoWrite(t *testing.T) {
	fix := fixtureDir(t)
	work := t.TempDir()

	base := filepath.Join(work, "base.ts")
	local := filepath.Join(work, "local.ts")
	master := filepath.Join(work, "master.ts")
	copyFixture(t, filepath.Join(fix, "base.ts"), base)
	copyFixture(t, filepath.Join(fix, "local.ts"), local)
	copyFixture(t, filepath.Join(fix, "master.ts"), master)

	before, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	conflict, err := os.ReadFile(filepath.Join(fix, "conflict.ts"))
	if err != nil {
		t.Fatal(err)
	}

	err = engine.RunWith([]string{base, local, master}, engine.Options{
		SkipDebounce: true,
		Resolver: ai.ResolveFunc(func(string) (string, error) {
			return "", errors.New("boom")
		}),
		StructuralMerge: func(_, _, _ string) ([]byte, error) {
			return conflict, errors.New("simulated structural conflict")
		},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "failed to resolve conflict") {
		t.Fatalf("unexpected error: %v", err)
	}

	after, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("local file should be unchanged on LLM failure")
	}
}

func TestRunWith_StructuralSuccess_WritesLocal(t *testing.T) {
	fx := fixtureDir(t)
	work := t.TempDir()

	base := filepath.Join(work, "base.ts")
	local := filepath.Join(work, "local.ts")
	master := filepath.Join(work, "master.ts")
	copyFixture(t, filepath.Join(fx, "base.ts"), base)
	copyFixture(t, filepath.Join(fx, "local.ts"), local)
	copyFixture(t, filepath.Join(fx, "master.ts"), master)

	clean := []byte("export function greet(name: string): string {\n  return \"merged\";\n}\n")
	calledLLM := false

	err := engine.RunWith([]string{base, local, master}, engine.Options{
		SkipDebounce: true,
		Resolver: ai.ResolveFunc(func(string) (string, error) {
			calledLLM = true
			return "", errors.New("should not be called")
		}),
		StructuralMerge: func(_, _, _ string) ([]byte, error) {
			return clean, nil
		},
	})
	if err != nil {
		t.Fatalf("RunWith: %v", err)
	}
	if calledLLM {
		t.Fatal("LLM should not run when structural merge succeeds")
	}

	got, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(clean) {
		t.Fatalf("got %q want %q", got, clean)
	}
}
