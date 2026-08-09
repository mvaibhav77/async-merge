package ai

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestIsRetriable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"503", &statusError{status: 503, msg: "503"}, true},
		{"429", &statusError{status: 429, msg: "429"}, true},
		{"401", &statusError{status: 401, msg: "401"}, false},
		{"connection refused", errors.New("dial tcp: connection refused"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRetriable(tt.err); got != tt.want {
				t.Fatalf("isRetriable(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestResolveWithGroqOnce_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	}))
	defer srv.Close()

	oldClient := llmClient
	llmClient = &http.Client{Timeout: 10 * time.Millisecond}
	defer func() { llmClient = oldClient }()

	t.Setenv("GROQ_API_KEY", "test-key")
	t.Setenv("GROQ_ENDPOINT", srv.URL)

	_, err := resolveWithGroqOnce("prompt")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !isRetriable(err) {
		t.Fatalf("expected retriable error, got %v", err)
	}
}

func TestResolveWithLLM_NoAPIKeys(t *testing.T) {
	os.Unsetenv("GROQ_API_KEY")
	t.Setenv("OLLAMA_ENDPOINT", "http://127.0.0.1:1")

	_, err := ResolveWithLLM("test")
	if err == nil {
		t.Fatal("expected error when ollama unreachable")
	}
}

func TestResolveWithLLM_RecordsGroqModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"return 1;"}}]}`))
	}))
	defer srv.Close()

	t.Setenv("GROQ_API_KEY", "test-key")
	t.Setenv("GROQ_ENDPOINT", srv.URL)
	t.Setenv("GROQ_MODEL", "llama-3.3-70b-versatile")

	_, err := ResolveWithLLM("prompt")
	if err != nil {
		t.Fatalf("ResolveWithLLM: %v", err)
	}
	provider, model := LastUsedModel()
	if provider != "groq" || model != "llama-3.3-70b-versatile" {
		t.Fatalf("LastUsedModel() = %q / %q", provider, model)
	}
	if got := FormatLastUsedModel(); got != "groq / llama-3.3-70b-versatile" {
		t.Fatalf("FormatLastUsedModel() = %q", got)
	}
}

func TestShowModelInUI_DefaultOn(t *testing.T) {
	t.Setenv("ASYNC_MERGE_SHOW_MODEL", "")
	if !ShowModelInUI() {
		t.Fatal("expected show model on by default")
	}
	t.Setenv("ASYNC_MERGE_SHOW_MODEL", "0")
	if ShowModelInUI() {
		t.Fatal("expected show model off when ASYNC_MERGE_SHOW_MODEL=0")
	}
}
