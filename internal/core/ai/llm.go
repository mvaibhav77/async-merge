package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"async-merge/internal/core/ui"
)

const systemPrompt = `You are an expert strict code merging engine. Resolve the Git conflict markers in the provided file.
CRITICAL INSTRUCTIONS:
1. You MUST keep the logic, interfaces, and variables from BOTH branches.
2. If two branches modify the same switch statement, combine all cases.
3. If two branches modify the same function, interleave their logic. DO NOT delete one feature in favor of another.
Output ONLY the valid, merged code inside <merged> tags. No explanations. No markdown formatting outside the tags.`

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
	if os.Getenv("GROQ_API_KEY") != "" {
		ui.LogInfo("attempting groq API resolution")
		resolvedCode, err := ResolveWithGroq(prompt)
		if err == nil {
			ui.LogInfo("✅ groq API call succeeded")
			return resolvedCode, nil
		}

		ui.LogInfo(fmt.Sprintf("❌ groq API call failed (%v); falling back to ollama", err))
	}

	return ResolveWithOllama(prompt)
}

func ResolveWithOllama(prompt string) (string, error) {
	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = "qwen2.5-coder"
	}

	endpoint := os.Getenv("OLLAMA_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:11434/api/generate"
	}

	ui.LogInfo(fmt.Sprintf("attempting ollama API resolution (model=%s, endpoint=%s)", model, endpoint))

	reqData := OllamaRequest{
		Model:  model,
		System: systemPrompt,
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

	resp, err := http.Post(endpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var ollamaResp OllamaResponse
	if err := json.Unmarshal(bodyBytes, &ollamaResp); err != nil {
		return "", err
	}

	ui.LogInfo("ollama API call succeeded")
	return cleanLLMOutput(ollamaResp.Response), nil
}

func ResolveWithGroq(prompt string) (string, error) {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("GROQ_API_KEY is not set")
	}

	fmt.Printf("DEBUG: API Key Length is %d\n", len(apiKey))

	model := os.Getenv("GROQ_MODEL")
	if model == "" {
		model = "llama-3.3-70b-versatile"
	}

	endpoint := os.Getenv("GROQ_ENDPOINT")
	if endpoint == "" {
		endpoint = "https://api.groq.com/openai/v1/chat/completions"
	}

	ui.LogInfo(fmt.Sprintf("groq: model=%s, endpoint=%s", model, endpoint))

	reqData := GroqRequest{
		Model: model,
		Messages: []groqMessage{
			{
				Role:    "system",
				Content: systemPrompt,
			},
			{
				Role:    "user",
				Content: prompt,
			},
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

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("groq API returned status %d", resp.StatusCode)
	}

	var groqResp GroqResponse
	if err := json.Unmarshal(bodyBytes, &groqResp); err != nil {
		return "", err
	}

	if len(groqResp.Choices) == 0 {
		return "", fmt.Errorf("groq API returned no choices")
	}

	ui.LogInfo("groq API call succeeded")
	return cleanLLMOutput(groqResp.Choices[0].Message.Content), nil
}

func cleanLLMOutput(raw string) string {
  reXML := regexp.MustCompile(`(?s)<merged>\s*(.*?)\s*(</merged>|$)`)
  xmlMatches := reXML.FindStringSubmatch(raw)

  code := raw
  if len(xmlMatches) > 1 {
    code = xmlMatches[1]
  }

  trimmed := strings.TrimSpace(code)
  ui.LogInfo(fmt.Sprintf("cleaning LLM output: %s", trimmed))
	reFences := regexp.MustCompile("(?s)```[^\\n]*\\s*(.*?)\\s*```")
  fenceMatches := reFences.FindStringSubmatch(trimmed)
  if len(fenceMatches) > 1 {
    return strings.TrimSpace(fenceMatches[1])
  }

  return trimmed
}