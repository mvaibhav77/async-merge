package config

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// SetupOptions are inputs for RunSetup / Setup.
type SetupOptions struct {
	GroqKey        string
	GroqModel      string
	GroqEndpoint   string
	OllamaModel    string
	OllamaEndpoint string
	Show           bool
	Stdin          io.Reader
	Stdout         io.Writer
	Stderr         io.Writer
	AllowPrompt    bool // false disables interactive wizard (tests / non-TTY scripts)
}

// RunSetup implements `async-merge setup`.
// With no write flags, runs a guided interactive wizard (default UX).
// Flags enable non-interactive / scripted setup.
func RunSetup(args []string) error {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	opts := SetupOptions{
		Stdin:       os.Stdin,
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
		AllowPrompt: true,
	}
	fs.StringVar(&opts.GroqKey, "groq-key", "", "Groq API key (non-interactive)")
	fs.StringVar(&opts.GroqModel, "groq-model", "", "Groq model name (non-interactive)")
	fs.StringVar(&opts.GroqEndpoint, "groq-endpoint", "", "Groq API endpoint URL (non-interactive)")
	fs.StringVar(&opts.OllamaModel, "ollama-model", "", "Ollama model name (non-interactive)")
	fs.StringVar(&opts.OllamaEndpoint, "ollama-endpoint", "", "Ollama generate endpoint URL (non-interactive)")
	fs.BoolVar(&opts.Show, "show", false, "print config path and redacted status; do not write")

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("async-merge setup: %w", err)
	}
	return Setup(opts)
}

func (opts SetupOptions) hasWriteFlags() bool {
	return strings.TrimSpace(opts.GroqKey) != "" ||
		strings.TrimSpace(opts.GroqModel) != "" ||
		strings.TrimSpace(opts.GroqEndpoint) != "" ||
		strings.TrimSpace(opts.OllamaModel) != "" ||
		strings.TrimSpace(opts.OllamaEndpoint) != ""
}

// Setup performs show, interactive wizard, or flag-based write.
func Setup(opts SetupOptions) error {
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	if opts.Stdin == nil {
		opts.Stdin = os.Stdin
	}

	path, err := Path()
	if err != nil {
		return err
	}

	if opts.Show {
		return showConfig(opts.Stdout, path)
	}

	// Default UX: full interactive wizard when no --flags were passed.
	if !opts.hasWriteFlags() {
		if !opts.AllowPrompt {
			return fmt.Errorf("async-merge setup: interactive mode requires a TTY (or pass --groq-key / other flags)")
		}
		return runInteractiveSetup(opts, path)
	}

	return setupFromFlags(opts, path)
}

func setupFromFlags(opts SetupOptions, path string) error {
	values := map[string]string{}
	set := func(key, fromFlag string) {
		if strings.TrimSpace(fromFlag) != "" {
			values[key] = strings.TrimSpace(fromFlag)
		}
	}
	set("GROQ_API_KEY", opts.GroqKey)
	set("GROQ_MODEL", opts.GroqModel)
	set("GROQ_ENDPOINT", opts.GroqEndpoint)
	set("OLLAMA_MODEL", opts.OllamaModel)
	set("OLLAMA_ENDPOINT", opts.OllamaEndpoint)

	if len(values) == 0 {
		return fmt.Errorf("async-merge setup: no settings provided")
	}
	if err := Save(values); err != nil {
		return err
	}
	fmt.Fprintf(opts.Stdout, "async-merge: wrote config %s\n", path)
	return nil
}

func runInteractiveSetup(opts SetupOptions, path string) error {
	existing, err := Load()
	if err != nil {
		return err
	}
	sc := bufio.NewScanner(opts.Stdin)
	out := opts.Stdout

	fmt.Fprintln(out, "async-merge setup")
	fmt.Fprintln(out, "")
	fmt.Fprintf(out, "Config file: %s\n", path)
	fmt.Fprintln(out, "Permissions: 0600 (user-only). Process env overrides this file.")
	fmt.Fprintln(out, "Leave an answer blank to keep the current value (or the default).")
	fmt.Fprintln(out, "")

	choice, err := promptWithScanner(sc, out, "Provider — 1) Groq  2) Ollama  3) Both [1]: ")
	if err != nil {
		return err
	}
	if choice == "" {
		choice = "1"
	}

	useGroq := choice == "1" || choice == "3"
	useOllama := choice == "2" || choice == "3"
	if !useGroq && !useOllama {
		return fmt.Errorf("async-merge setup: choose 1, 2, or 3")
	}

	values := map[string]string{}

	if useGroq {
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "--- Groq ---")
		keyHint := "none"
		if existing["GROQ_API_KEY"] != "" {
			keyHint = "keep " + redact(existing["GROQ_API_KEY"])
		} else if os.Getenv("GROQ_API_KEY") != "" {
			keyHint = "env already set (optional to save)"
		}
		key, err := promptWithScanner(sc, out, fmt.Sprintf("API key [%s]: ", keyHint))
		if err != nil {
			return err
		}
		switch {
		case key != "":
			values["GROQ_API_KEY"] = key
		case existing["GROQ_API_KEY"] != "":
			// keep existing via Save merge — nothing to set
		default:
			// no key yet
		}

		modelDefault := firstNonEmpty(existing["GROQ_MODEL"], "llama-3.3-70b-versatile")
		model, err := promptWithScanner(sc, out, fmt.Sprintf("Model [%s]: ", modelDefault))
		if err != nil {
			return err
		}
		if model == "" {
			model = modelDefault
		}
		values["GROQ_MODEL"] = model

		epDefault := firstNonEmpty(existing["GROQ_ENDPOINT"], "(default Groq API)")
		ep, err := promptWithScanner(sc, out, fmt.Sprintf("Endpoint [%s]: ", epDefault))
		if err != nil {
			return err
		}
		if ep != "" {
			values["GROQ_ENDPOINT"] = ep
		} else if existing["GROQ_ENDPOINT"] != "" {
			values["GROQ_ENDPOINT"] = existing["GROQ_ENDPOINT"]
		}
	}

	if useOllama {
		fmt.Fprintln(out, "")
		fmt.Fprintln(out, "--- Ollama ---")
		modelDefault := firstNonEmpty(existing["OLLAMA_MODEL"], "qwen2.5-coder")
		model, err := promptWithScanner(sc, out, fmt.Sprintf("Model [%s]: ", modelDefault))
		if err != nil {
			return err
		}
		if model == "" {
			model = modelDefault
		}
		values["OLLAMA_MODEL"] = model

		epDefault := firstNonEmpty(existing["OLLAMA_ENDPOINT"], "http://localhost:11434/api/generate")
		ep, err := promptWithScanner(sc, out, fmt.Sprintf("Endpoint [%s]: ", epDefault))
		if err != nil {
			return err
		}
		if ep == "" {
			ep = epDefault
		}
		values["OLLAMA_ENDPOINT"] = ep
	}

	// Require at least one usable Groq key in config/env if Groq was selected.
	if useGroq {
		hasKey := values["GROQ_API_KEY"] != "" || existing["GROQ_API_KEY"] != "" || os.Getenv("GROQ_API_KEY") != ""
		if !hasKey && !useOllama {
			return fmt.Errorf("async-merge setup: Groq API key is required (or choose Ollama)")
		}
		if !hasKey {
			fmt.Fprintln(out, "Note: no Groq API key saved; Ollama-only settings will be written.")
		}
	}

	fmt.Fprintln(out, "")
	fmt.Fprintln(out, "Will write:")
	printPending(out, values, existing)
	confirm, err := promptWithScanner(sc, out, "Save? [Y/n]: ")
	if err != nil {
		return err
	}
	confirm = strings.ToLower(strings.TrimSpace(confirm))
	if confirm == "n" || confirm == "no" {
		fmt.Fprintln(out, "Aborted — config not changed.")
		return nil
	}

	if err := Save(values); err != nil {
		return err
	}
	fmt.Fprintf(out, "\nSaved %s\n", path)
	fmt.Fprintln(out, "Git merge driver and CLI will load this file (env still wins if set).")
	return nil
}

func printPending(w io.Writer, values, existing map[string]string) {
	for _, k := range KnownKeys {
		v := values[k]
		if v == "" {
			continue
		}
		if strings.Contains(k, "KEY") {
			fmt.Fprintf(w, "  %s=%s\n", k, redact(v))
		} else {
			fmt.Fprintf(w, "  %s=%s\n", k, v)
		}
	}
	// Mention kept key
	if values["GROQ_API_KEY"] == "" && existing["GROQ_API_KEY"] != "" {
		fmt.Fprintf(w, "  GROQ_API_KEY=%s (unchanged)\n", redact(existing["GROQ_API_KEY"]))
	}
}

func showConfig(w io.Writer, path string) error {
	fmt.Fprintf(w, "config path: %s\n", path)
	vals, err := Load()
	if err != nil {
		return err
	}
	if len(vals) == 0 {
		fmt.Fprintln(w, "(file missing or empty)")
	}
	for _, k := range KnownKeys {
		v := vals[k]
		env := os.Getenv(k)
		switch {
		case env != "":
			fmt.Fprintf(w, "%s: set in environment (overrides config)\n", k)
		case v != "":
			if strings.Contains(k, "KEY") {
				fmt.Fprintf(w, "%s: set in config (%s)\n", k, redact(v))
			} else {
				fmt.Fprintf(w, "%s: %s\n", k, v)
			}
		default:
			fmt.Fprintf(w, "%s: unset\n", k)
		}
	}
	return nil
}

func promptWithScanner(sc *bufio.Scanner, out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	if !sc.Scan() {
		if err := sc.Err(); err != nil {
			return "", fmt.Errorf("async-merge setup: read input: %w", err)
		}
		return "", nil
	}
	return strings.TrimSpace(sc.Text()), nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func redact(v string) string {
	if len(v) <= 8 {
		return "********"
	}
	return v[:4] + "…" + v[len(v)-4:]
}
