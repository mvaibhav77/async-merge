package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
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

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: async-merge <base> <local> <master>")
		os.Exit(1)
	}

	baseFile := os.Args[1]
	localFile := os.Args[2]
	masterFile := os.Args[3]

	fmt.Println("async-merge intercepting conflict...")

	// FIX 1: Use CombinedOutput
	cmd := exec.Command("mergiraf", "merge", baseFile, localFile, masterFile)
	output, err := cmd.CombinedOutput()

	// FIX 2: Use Printf for %v formatting
	fmt.Printf("Mergiraf Error state: %v\n", err)
	// fmt.Printf("Mergiraf output:\n%s\n", string(output)) // Uncomment if you want to see the raw output

	if err == nil {
		os.WriteFile(localFile, output, 0644)
		fmt.Println("Mergiraf resolved structural conflicts safely.")
		os.Exit(0)
	}

	fmt.Println("Mergiraf hit a logic overlap. Escalating to LLM...")

	fileWithConflicts := string(output)

	prompt := fmt.Sprintf(`You are a strict code merging engine. Resolve the Git conflict markers (<<<<<<<, =======, >>>>>>>) in this file.
Keep the logic from BOTH branches.
Output ONLY the valid, merged code inside <merged> tags. Do not explain.

<file>
%s
</file>

<merged>
`, fileWithConflicts)

	fmt.Println("\n--- Sending partially resolved file to LLM ---")

	resolvedCode, resolveErr := resolveWithLLM(prompt)
	if resolveErr != nil {
		fmt.Println("LLM Resolution failed:", resolveErr)
		os.Exit(1)
	}

	fmt.Println("LLM Clean Output generated. Writing to file...")

	err = os.WriteFile(localFile, []byte(resolvedCode), 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		os.Exit(1)
	}

	fmt.Println("✅ Successfully resolved and saved to", localFile)
	os.Exit(0)
}

func resolveWithLLM(prompt string) (string, error) {
	reqData := OllamaRequest{
		Model:  "qwen2.5-coder",
		// FIX 3: Match the system prompt to expect the XML tags
		System: "You output only valid code inside <merged> tags without <merged> tags. No explanations. No inline comments.",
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
	err = json.Unmarshal(bodyBytes, &ollamaResp)
	if err != nil {
		return "", err
	}

	cleanCode := cleanLLMOutput(ollamaResp.Response)

	return cleanCode, nil
}

// FIX 4: Update the regex to extract code from <merged> tags!
func cleanLLMOutput(raw string) string {
	// First, try to extract from XML tags
	reXML := regexp.MustCompile("(?s)<merged>\\s*(.*?)\\s*(</merged>|$)")
	xmlMatches := reXML.FindStringSubmatch(raw)
	if len(xmlMatches) > 1 {
		code := strings.ReplaceAll(xmlMatches[1], "```typescript", "")
		code = strings.ReplaceAll(code, "```javascript", "")
		code = strings.ReplaceAll(code, "```", "")
		return strings.TrimSpace(code)
	}

	// Fallback to markdown backticks if the LLM ignores the XML instruction
	reMD := regexp.MustCompile("(?s)```[a-zA-Z]*\\s*(.*?)\\s*```")
	mdMatches := reMD.FindStringSubmatch(raw)
	if len(mdMatches) > 1 {
		return strings.TrimSpace(mdMatches[1])
	}

	return strings.TrimSpace(raw)
}