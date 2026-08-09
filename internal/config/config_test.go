package config

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func withTempConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	// Prefer XDG on Unix; UserConfigDir on Windows uses AppData — override HOME/USERPROFILE.
	t.Setenv("XDG_CONFIG_HOME", dir)
	if runtime.GOOS == "windows" {
		t.Setenv("AppData", dir)
	}
	return dir
}

func TestSaveLoadRoundTrip(t *testing.T) {
	withTempConfig(t)
	want := map[string]string{
		"GROQ_API_KEY": "test-key-12345678",
		"GROQ_MODEL":   "llama-test",
	}
	if err := Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got["GROQ_API_KEY"] != want["GROQ_API_KEY"] || got["GROQ_MODEL"] != want["GROQ_MODEL"] {
		t.Fatalf("Load() = %v, want %v", got, want)
	}
}

func TestLoadMissingFile(t *testing.T) {
	withTempConfig(t)
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty map, got %v", got)
	}
}

func TestSaveMode0600(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix file modes")
	}
	withTempConfig(t)
	if err := Save(map[string]string{"GROQ_API_KEY": "abc"}); err != nil {
		t.Fatal(err)
	}
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Fatalf("mode = %o, want 0600", st.Mode().Perm())
	}
}

func TestApplyToEnvDoesNotOverride(t *testing.T) {
	withTempConfig(t)
	if err := Save(map[string]string{"GROQ_API_KEY": "from-file", "GROQ_MODEL": "from-file-model"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GROQ_API_KEY", "from-env")
	os.Unsetenv("GROQ_MODEL")

	if err := ApplyToEnv(); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("GROQ_API_KEY"); got != "from-env" {
		t.Fatalf("GROQ_API_KEY = %q, want from-env", got)
	}
	if got := os.Getenv("GROQ_MODEL"); got != "from-file-model" {
		t.Fatalf("GROQ_MODEL = %q, want from-file-model", got)
	}
}

func TestApplyToEnvFillsMissing(t *testing.T) {
	withTempConfig(t)
	if err := Save(map[string]string{"GROQ_API_KEY": "file-key"}); err != nil {
		t.Fatal(err)
	}
	os.Unsetenv("GROQ_API_KEY")
	if err := ApplyToEnv(); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("GROQ_API_KEY"); got != "file-key" {
		t.Fatalf("GROQ_API_KEY = %q, want file-key", got)
	}
}

func TestPathUnderConfigHome(t *testing.T) {
	root := withTempConfig(t)
	p, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(p, root) {
		t.Fatalf("Path() = %q, want under %q", p, root)
	}
	if filepath.Base(p) != "config" {
		t.Fatalf("base = %q, want config", filepath.Base(p))
	}
}

func TestSetupFlagsWrite(t *testing.T) {
	withTempConfig(t)
	var out strings.Builder
	err := Setup(SetupOptions{
		GroqKey:     "flag-key-xxxxxxxx",
		GroqModel:   "flag-model",
		AllowPrompt: false,
		Stdout:      &out,
		Stderr:      &out,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got["GROQ_API_KEY"] != "flag-key-xxxxxxxx" || got["GROQ_MODEL"] != "flag-model" {
		t.Fatalf("got %v", got)
	}
	if !strings.Contains(out.String(), "wrote config") {
		t.Fatalf("expected success message, got %q", out.String())
	}
}

func TestSetupInteractiveWizard(t *testing.T) {
	withTempConfig(t)
	in := strings.NewReader(strings.Join([]string{
		"3", // both
		"interactive-key-abcdef",
		"my-groq-model",
		"", // default endpoint
		"my-ollama",
		"http://localhost:11434/api/generate",
		"y",
		"",
	}, "\n"))
	var out strings.Builder
	err := Setup(SetupOptions{
		AllowPrompt: true,
		Stdin:       in,
		Stdout:      &out,
		Stderr:      &out,
	})
	if err != nil {
		t.Fatalf("Setup: %v\n%s", err, out.String())
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got["GROQ_API_KEY"] != "interactive-key-abcdef" {
		t.Fatalf("key = %q", got["GROQ_API_KEY"])
	}
	if got["GROQ_MODEL"] != "my-groq-model" {
		t.Fatalf("groq model = %q", got["GROQ_MODEL"])
	}
	if got["OLLAMA_MODEL"] != "my-ollama" {
		t.Fatalf("ollama model = %q", got["OLLAMA_MODEL"])
	}
	if !strings.Contains(out.String(), "Saved") {
		t.Fatalf("expected Saved message, got:\n%s", out.String())
	}
}

func TestSetupInteractiveAbort(t *testing.T) {
	withTempConfig(t)
	_ = Save(map[string]string{"GROQ_API_KEY": "keep-me-please"})
	in := strings.NewReader("1\nnew-key-should-not-save\n\n\nn\n")
	var out strings.Builder
	err := Setup(SetupOptions{
		AllowPrompt: true,
		Stdin:       in,
		Stdout:      &out,
		Stderr:      &out,
	})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := Load()
	if got["GROQ_API_KEY"] != "keep-me-please" {
		t.Fatalf("abort should not overwrite, got %v", got)
	}
	if !strings.Contains(out.String(), "Aborted") {
		t.Fatalf("expected Aborted, got:\n%s", out.String())
	}
}

func TestSetupNoFlagsRequiresInteractive(t *testing.T) {
	withTempConfig(t)
	err := Setup(SetupOptions{AllowPrompt: false, Stdout: io.Discard})
	if err == nil {
		t.Fatal("expected error when interactive disabled and no flags")
	}
}

func TestSetupShow(t *testing.T) {
	withTempConfig(t)
	_ = Save(map[string]string{"GROQ_API_KEY": "secretkey123456"})
	var out strings.Builder
	if err := Setup(SetupOptions{Show: true, AllowPrompt: false, Stdout: &out}); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if !strings.Contains(s, "config path:") {
		t.Fatalf("missing path: %s", s)
	}
	if strings.Contains(s, "secretkey123456") {
		t.Fatalf("key should be redacted: %s", s)
	}
}

func TestRunSetupParse(t *testing.T) {
	withTempConfig(t)
	if err := RunSetup([]string{"--groq-key", "k", "--groq-model", "m"}); err != nil {
		t.Fatal(err)
	}
	got, _ := Load()
	if got["GROQ_API_KEY"] != "k" {
		t.Fatalf("got %v", got)
	}
}
