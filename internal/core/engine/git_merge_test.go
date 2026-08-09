package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"async-merge/internal/core/ai"
)

func TestRunGitMerge_UsageTooFewArgs(t *testing.T) {
	code := runGitMerge([]string{"a", "b"}, func([]string) error {
		t.Fatal("merge should not be called")
		return nil
	})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestRunGitMerge_UsageEmptyArgs(t *testing.T) {
	code := runGitMerge(nil, func([]string) error {
		t.Fatal("merge should not be called")
		return nil
	})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestRunGitMerge_SuccessPassesPathnameWhenPresent(t *testing.T) {
	var got []string
	code := runGitMerge([]string{"base", "local", "other", "file.ts", "ignored"}, func(args []string) error {
		got = append([]string(nil), args...)
		return nil
	})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := []string{"base", "local", "other", "file.ts"}
	if len(got) != 4 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Fatalf("merge args = %v, want %v", got, want)
	}
}

func TestRunGitMerge_SuccessThreeArgsOnly(t *testing.T) {
	var got []string
	code := runGitMerge([]string{"base", "local", "other"}, func(args []string) error {
		got = append([]string(nil), args...)
		return nil
	})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if len(got) != 3 {
		t.Fatalf("merge args = %v, want 3 args", got)
	}
}

func TestRunGitMerge_MergeErrorFailClosed(t *testing.T) {
	code := runGitMerge([]string{"base", "local", "other"}, func([]string) error {
		return errors.New("async-merge: error: boom")
	})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestRunGitMerge_UnsupportedFileTypeFailClosed(t *testing.T) {
	// Real Run path: unsupported extension fails closed before I/O.
	code := RunGitMerge([]string{"/tmp/base.txt", "/tmp/local.txt", "/tmp/other.txt"})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1 for unsupported language", code)
	}
}

func TestRunGitMerge_PublicEntrypointDelegates(t *testing.T) {
	code := RunGitMerge([]string{"only-one"})
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestRunWith_LanguageFromGitPathname(t *testing.T) {
	dir := t.TempDir()
	// Git-style temps have no extension; language comes from %P.
	base := filepath.Join(dir, ".merge_file_base")
	local := filepath.Join(dir, ".merge_file_local")
	other := filepath.Join(dir, ".merge_file_other")
	pathName := filepath.Join(dir, "greet.ts")
	src := []byte("export const n = 1;\n")
	for _, p := range []string{base, local, other} {
		if err := os.WriteFile(p, src, 0600); err != nil {
			t.Fatal(err)
		}
	}

	noop := ai.ResolveFunc(func(string) (string, error) {
		t.Fatal("resolver should not run when structural merge succeeds")
		return "", nil
	})

	err := RunWith([]string{base, local, other}, Options{
		SkipDebounce: true,
		Resolver:     noop,
		StructuralMerge: func(_, _, _ string) ([]byte, error) {
			return src, nil
		},
	})
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("expected unsupported without pathname, got %v", err)
	}

	err = RunWith([]string{base, local, other, pathName}, Options{
		SkipDebounce: true,
		Resolver:     noop,
		StructuralMerge: func(_, _, _ string) ([]byte, error) {
			return src, nil
		},
	})
	if err != nil {
		t.Fatalf("expected success with pathname: %v", err)
	}
	got, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(src) {
		t.Fatalf("local content = %q, want %q", got, src)
	}
}
