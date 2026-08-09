package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"async-merge/internal/core/ui"
)

const (
	llmRequestTimeout   = 20 * time.Second
	maxTransportRetries = 3
)

var llmClient = &http.Client{Timeout: llmRequestTimeout}

var (
	lastUsedMu       sync.Mutex
	lastUsedProvider string
	lastUsedModel    string
)

// LastUsedModel returns the provider/model from the most recent successful ResolveWithLLM call.
func LastUsedModel() (provider, model string) {
	lastUsedMu.Lock()
	defer lastUsedMu.Unlock()
	return lastUsedProvider, lastUsedModel
}

// FormatLastUsedModel returns e.g. "groq / llama-3.3-70b-versatile", or "" if unknown.
func FormatLastUsedModel() string {
	p, m := LastUsedModel()
	if p == "" || m == "" {
		return ""
	}
	return p + " / " + m
}

func setLastUsedModel(provider, model string) {
	lastUsedMu.Lock()
	defer lastUsedMu.Unlock()
	lastUsedProvider = provider
	lastUsedModel = model
}

func clearLastUsedModel() {
	lastUsedMu.Lock()
	defer lastUsedMu.Unlock()
	lastUsedProvider = ""
	lastUsedModel = ""
}

// ShowModelInUI reports whether terminal output should include the resolved model.
// Default on for local/dev; set ASYNC_MERGE_SHOW_MODEL=0 to hide.
func ShowModelInUI() bool {
	return os.Getenv("ASYNC_MERGE_SHOW_MODEL") != "0"
}

func groqModelName() string {
	if m := os.Getenv("GROQ_MODEL"); m != "" {
		return m
	}
	return "llama-3.3-70b-versatile"
}

func ollamaModelName() string {
	if m := os.Getenv("OLLAMA_MODEL"); m != "" {
		return m
	}
	return "qwen2.5-coder"
}

type statusError struct {
	status int
	msg    string
}

func (e *statusError) Error() string {
	return e.msg
}

type OllamaOptions struct {
	Temperature float32 `json:"temperature"`
}

type OllamaRequest struct {
	Model   string        `json:"model"`
	System  string        `json:"system"`
	Prompt  string        `json:"prompt"`
	Stream  bool          `json:"stream"`
	Options OllamaOptions `json:"options"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}

type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GroqRequest struct {
	Model       string        `json:"model"`
	Messages    []groqMessage `json:"messages"`
	Temperature float32       `json:"temperature"`
	Stream      bool          `json:"stream"`
}

type GroqResponse struct {
	Choices []struct {
		Message groqMessage `json:"message"`
	} `json:"choices"`
}

func ResolveWithLLM(prompt string) (string, error) {
	clearLastUsedModel()

	if os.Getenv("GROQ_API_KEY") != "" {
		ui.File("attempting groq API resolution")
		resolvedCode, err := resolveWithGroqRetry(prompt)
		if err == nil {
			setLastUsedModel("groq", groqModelName())
			ui.Filef("groq API call succeeded (model=%s)", groqModelName())
			return resolvedCode, nil
		}
		ui.Filef("groq API call failed (%v); falling back to ollama", err)
	}

	resolvedCode, err := resolveWithOllamaRetry(prompt)
	if err == nil {
		setLastUsedModel("ollama", ollamaModelName())
		ui.Filef("ollama API call succeeded (model=%s)", ollamaModelName())
	}
	return resolvedCode, err
}

func resolveWithGroqRetry(prompt string) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= maxTransportRetries; attempt++ {
		resolvedCode, err := resolveWithGroqOnce(prompt)
		if err == nil {
			return resolvedCode, nil
		}
		lastErr = err
		if !isRetriable(err) || attempt == maxTransportRetries {
			return "", lastErr
		}
		ui.Filef("groq transport retry %d/%d: %v", attempt, maxTransportRetries, err)
	}
	return "", lastErr
}

func resolveWithOllamaRetry(prompt string) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= maxTransportRetries; attempt++ {
		resolvedCode, err := resolveWithOllamaOnce(prompt)
		if err == nil {
			return resolvedCode, nil
		}
		lastErr = err
		if !isRetriable(err) || attempt == maxTransportRetries {
			return "", lastErr
		}
		ui.Filef("ollama transport retry %d/%d: %v", attempt, maxTransportRetries, err)
	}
	return "", lastErr
}

func isRetriable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var se *statusError
	if errors.As(err, &se) {
		return se.status == 429 || se.status == 502 || se.status == 503 || se.status == 504
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "connection reset")
}

func resolveWithOllamaOnce(prompt string) (string, error) {
	model := ollamaModelName()

	endpoint := os.Getenv("OLLAMA_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:11434/api/generate"
	}

	ui.Filef("ollama request model=%s endpoint=%s", model, endpoint)

	reqData := OllamaRequest{
		Model:  model,
		System: SystemPrompt(),
		Prompt: prompt,
		Stream: false,
		Options: OllamaOptions{
			Temperature: 0.0,
		},
	}

	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return "", err
	}

	resp, err := llmClient.Post(endpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &statusError{status: resp.StatusCode, msg: fmt.Sprintf("ollama API returned status %d", resp.StatusCode)}
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(bodyBytes, &ollamaResp); err != nil {
		return "", err
	}

	cleaned := cleanLLMOutput(ollamaResp.Response)
	ui.Filef("ollama cleaned output:\n%s", cleaned)
	return cleaned, nil
}

func resolveWithGroqOnce(prompt string) (string, error) {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("GROQ_API_KEY is not set")
	}

	model := groqModelName()

	endpoint := os.Getenv("GROQ_ENDPOINT")
	if endpoint == "" {
		endpoint = "https://api.groq.com/openai/v1/chat/completions"
	}

	ui.Filef("groq request model=%s endpoint=%s", model, endpoint)

	reqData := GroqRequest{
		Model: model,
		Messages: []groqMessage{
			{Role: "system", Content: SystemPrompt()},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.0,
		Stream:      false,
	}

	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := llmClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &statusError{status: resp.StatusCode, msg: fmt.Sprintf("groq API returned status %d", resp.StatusCode)}
	}

	var groqResp GroqResponse
	if err := json.Unmarshal(bodyBytes, &groqResp); err != nil {
		return "", err
	}

	if len(groqResp.Choices) == 0 {
		return "", fmt.Errorf("groq API returned no choices")
	}

	cleaned := cleanLLMOutput(groqResp.Choices[0].Message.Content)
	ui.Filef("groq cleaned output:\n%s", cleaned)
	return cleaned, nil
}

func cleanLLMOutput(raw string) string {
	reXML := regexp.MustCompile(`(?s)<merged>\s*(.*?)\s*(</merged>|$)`)
	xmlMatches := reXML.FindStringSubmatch(raw)

	code := raw
	if len(xmlMatches) > 1 {
		code = xmlMatches[1]
	}

	trimmed := strings.TrimSpace(code)
	reFences := regexp.MustCompile("(?s)```[^\\n]*\\s*(.*?)\\s*```")
	fenceMatches := reFences.FindStringSubmatch(trimmed)
	if len(fenceMatches) > 1 {
		return strings.TrimSpace(fenceMatches[1])
	}

	return trimmed
}
