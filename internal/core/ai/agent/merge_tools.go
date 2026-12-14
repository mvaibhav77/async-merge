package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"async-merge/internal/core/syntax"
)

// codeArgs is the JSON shape tools expect: {"code":"..."}.
type codeArgs struct {
	Code string `json:"code"`
}

func parseCodeArgs(arguments string) (string, error) {
	arguments = strings.TrimSpace(arguments)
	if arguments == "" {
		return "", fmt.Errorf("missing arguments: need JSON {\"code\":\"...\"}")
	}
	var a codeArgs
	if err := json.Unmarshal([]byte(arguments), &a); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if a.Code == "" {
		return "", fmt.Errorf("missing \"code\" field")
	}
	return a.Code, nil
}

// ValidateSyntaxTool wraps syntax.ValidateSyntax for the agent loop.
// The model requests it; our code runs it and appends the result to working memory.
func ValidateSyntaxTool(filename string) Tool {
	return Tool{
		Name:        "validate_syntax",
		Description: "Check whether the given code parses for the file language. Arguments: JSON {\"code\":\"...\"}. Returns \"ok\" or an issue string.",
		Run: func(arguments string) (string, error) {
			code, err := parseCodeArgs(arguments)
			if err != nil {
				return "", err
			}
			// Wrap fragments so tree-sitter can parse a return/statement body.
			check := "function __async_merge_check() {\n" + code + "\n}\n"
			ok, issue := syntax.ValidateSyntax(check, filename)
			if ok {
				return "ok", nil
			}
			if issue == "" {
				issue = "syntax invalid"
			}
			return "fail: " + issue, nil
		},
	}
}
