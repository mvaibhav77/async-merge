package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// KnownKeys are the BYOK settings persisted by `async-merge setup`.
var KnownKeys = []string{
	"GROQ_API_KEY",
	"GROQ_MODEL",
	"GROQ_ENDPOINT",
	"OLLAMA_MODEL",
	"OLLAMA_ENDPOINT",
	"ASYNC_MERGE_SHOW_MODEL",
}

// Path returns ~/.config/async-merge/config (or OS equivalent via UserConfigDir).
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("async-merge: config: user config dir: %w", err)
	}
	return filepath.Join(dir, "async-merge", "config"), nil
}

// Dir returns the config directory containing the config file.
func Dir() (string, error) {
	p, err := Path()
	if err != nil {
		return "", err
	}
	return filepath.Dir(p), nil
}

// Load reads KEY=VALUE pairs from the config file.
// Missing file returns an empty map and nil error.
func Load() (map[string]string, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("async-merge: config: read: %w", err)
	}
	return parseDotenv(string(data)), nil
}

// Save writes values to the config file with mode 0600 (dir 0700).
// Only KnownKeys are written. Empty values are omitted.
func Save(values map[string]string) error {
	path, err := Path()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("async-merge: config: mkdir: %w", err)
	}

	existing, err := Load()
	if err != nil {
		return err
	}
	for k, v := range values {
		if strings.TrimSpace(v) == "" {
			continue
		}
		existing[k] = v
	}

	var b strings.Builder
	b.WriteString("# async-merge BYOK config (mode 0600). Process env overrides these values.\n")
	for _, k := range KnownKeys {
		if v, ok := existing[k]; ok && v != "" {
			b.WriteString(k)
			b.WriteByte('=')
			b.WriteString(escapeValue(v))
			b.WriteByte('\n')
		}
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(b.String()), 0600); err != nil {
		return fmt.Errorf("async-merge: config: write: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("async-merge: config: rename: %w", err)
	}
	// Re-assert mode in case umask interfered on create.
	if err := os.Chmod(path, 0600); err != nil {
		return fmt.Errorf("async-merge: config: chmod: %w", err)
	}
	return nil
}

// ApplyToEnv loads the config file and sets env vars only when unset.
func ApplyToEnv() error {
	vals, err := Load()
	if err != nil {
		return err
	}
	for _, k := range KnownKeys {
		v, ok := vals[k]
		if !ok || v == "" {
			continue
		}
		if os.Getenv(k) != "" {
			continue
		}
		if err := os.Setenv(k, v); err != nil {
			return fmt.Errorf("async-merge: config: setenv %s: %w", k, err)
		}
	}
	return nil
}

func parseDotenv(content string) map[string]string {
	out := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		val = strings.TrimSpace(val)
		val = unquote(val)
		out[key] = val
	}
	return out
}

func unquote(v string) string {
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'') {
			return v[1 : len(v)-1]
		}
	}
	return v
}

func escapeValue(v string) string {
	if strings.ContainsAny(v, " \t#\"'") || strings.Contains(v, "\n") {
		return `"` + strings.ReplaceAll(v, `"`, `\"`) + `"`
	}
	return v
}
