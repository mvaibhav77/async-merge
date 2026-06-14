package merge

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
)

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

func resolveWithLLM(prompt string) (string, error) {
	reqData := OllamaRequest{
		Model:  "qwen2.5-coder",
		System: "You output only valid code inside <merged> tags. No explanations. No inline comments.",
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

	resp, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(jsonData))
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

	return cleanLLMOutput(ollamaResp.Response), nil
}

func cleanLLMOutput(raw string) string {
	reXML := regexp.MustCompile(`(?s)<merged>\s*(.*?)\s*(</merged>|$)`)
	xmlMatches := reXML.FindStringSubmatch(raw)
	if len(xmlMatches) > 1 {
		code := strings.ReplaceAll(xmlMatches[1], "```typescript", "")
		code = strings.ReplaceAll(code, "```javascript", "")
		code = strings.ReplaceAll(code, "```", "")
		return strings.TrimSpace(code)
	}

	reMD := regexp.MustCompile("(?s)```[a-zA-Z]*\\s*(.*?)\\s*```")
	mdMatches := reMD.FindStringSubmatch(raw)
	if len(mdMatches) > 1 {
		return strings.TrimSpace(mdMatches[1])
	}

	return strings.TrimSpace(raw)
}