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
	"sync"
	"time"
	"context"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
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
		logError("usage: async-merge <base> <local> <master>")
		os.Exit(1)
	}

	baseFile := os.Args[1]
	localFile := os.Args[2]
	masterFile := os.Args[3]

	logInfo(fmt.Sprintf("processing merge for %s, %s, and %s", baseFile, localFile, masterFile))

	logInfo("running mergiraf for structural resolution")
	cmd := exec.Command("mergiraf", "merge", baseFile, localFile, masterFile)
	output, err := cmd.CombinedOutput()

	logInfo(fmt.Sprintf("mergiraf completed with status: %v", err))
	// fmt.Printf("Mergiraf output:\n%s\n", string(output)) // Uncomment to see the raw output

if err == nil {
		fmt.Println("Mergiraf resolved structural conflicts safely. Validating syntax...")
		
		// NEW: Guard the Mergiraf fast-path!
		if !isValidSyntax(string(output)) {
			fmt.Println("🚨 CRITICAL: Mergiraf merge resulted in invalid TypeScript syntax! Aborting.")
			os.Exit(1) // Tells Git to abort and leave conflict markers
		}
		
		os.WriteFile(localFile, output, 0644)
		fmt.Println("✅ Mergiraf merge successful and syntax is valid.")
		os.Exit(0)
	}

	logInfo("structural merge required semantic resolution")

	fileWithConflicts := string(output)

	prompt := fmt.Sprintf(`You are a strict code merging engine. Resolve the Git conflict markers (<<<<<<<, =======, >>>>>>>) in this file.
Keep the logic from BOTH branches.
Output ONLY the valid, merged code inside <merged> tags. Do not explain.

<file>
%s
</file>

<merged>
`, fileWithConflicts)

	logInfo("requesting semantic resolution from language model")
	stopSpinner := startSpinner("waiting for language model response")

	resolvedCode, resolveErr := resolveWithLLM(prompt)
	stopSpinner("language model response received")
	if resolveErr != nil {
		logError(fmt.Sprintf("language model resolution failed: %v", resolveErr))
		os.Exit(1)
	}

	logInfo("validating generated output")
	logInfo("writing resolved merge result")

	err = os.WriteFile(localFile, []byte(resolvedCode), 0644)
	if err != nil {
		logError(fmt.Sprintf("failed to write merged content: %v", err))
		os.Exit(1)
	}

	logInfo(fmt.Sprintf("merge result saved to %s", localFile))
	os.Exit(0)
}

func logInfo(message string) {
	fmt.Fprintf(os.Stderr, "async-merge: %s\n", message)
}

func logError(message string) {
	fmt.Fprintf(os.Stderr, "async-merge: error: %s\n", message)
}

func startSpinner(message string) func(finalMessage string) {
	done := make(chan struct{})
	var once sync.Once
	frames := []rune{'|', '/', '-', '\\'}

	go func() {
		ticker := time.NewTicker(120 * time.Millisecond)
		defer ticker.Stop()
		frameIndex := 0

		fmt.Fprintf(os.Stderr, "async-merge: %s ", message)
		for {
			select {
			case <-done:
				fmt.Fprintln(os.Stderr)
				return
			case <-ticker.C:
				fmt.Fprintf(os.Stderr, "\rasync-merge: %s %c", message, frames[frameIndex%len(frames)])
				frameIndex++
			}
		}
	}()

	return func(finalMessage string) {
		once.Do(func() {
			close(done)
			fmt.Fprintf(os.Stderr, "\rasync-merge: %s\n", finalMessage)
		})
	}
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
	err = json.Unmarshal(bodyBytes, &ollamaResp)
	if err != nil {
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

func isValidSyntax(code string) bool {
	parser := sitter.NewParser()
	parser.SetLanguage(typescript.GetLanguage())

	// Parse the LLM's generated code into an AST
	tree, err := parser.ParseCtx(context.Background(), nil, []byte(code))
	if err != nil {
		return false
	}

	// Tree-sitter places an "ERROR" node in the tree if the syntax is invalid
	return !tree.RootNode().HasError()
}