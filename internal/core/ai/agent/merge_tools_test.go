package agent

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateSyntaxTool(t *testing.T) {
	tool := ValidateSyntaxTool("x.ts")

	okArgs, _ := json.Marshal(map[string]string{"code": "const x = 1;\n"})
	out, err := tool.Run(string(okArgs))
	if err != nil {
		t.Fatal(err)
	}
	if out != "ok" {
		t.Fatalf("valid code: got %q", out)
	}

	badArgs, _ := json.Marshal(map[string]string{"code": "function ( {\n"})
	out, err = tool.Run(string(badArgs))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "fail:") {
		t.Fatalf("invalid code: got %q", out)
	}
}

func TestLoop_ValidateSyntaxFailIsSoftContinue(t *testing.T) {
	filename := "sample.ts"
	tools := []Tool{ValidateSyntaxTool(filename)}

	badCode := "function ( {"
	goodCode := "function ok() { return 1; }\n"
	badArgs, _ := json.Marshal(map[string]string{"code": badCode})

	model := NewScriptedModel(
		StepResult{
			Content: "checking syntax",
			ToolCalls: []ToolCall{
				{ID: "t1", Name: "validate_syntax", Arguments: string(badArgs)},
			},
		},
		StepResult{Content: goodCode},
	)

	var secondSawFail bool
	model.OnStep = func(stepIndex int, messages []Message) {
		if stepIndex != 1 {
			return
		}
		for _, m := range messages {
			if m.Role == RoleTool && strings.HasPrefix(m.Content, "fail:") {
				secondSawFail = true
			}
		}
	}

	loop := &Loop{Model: model, Tools: tools, MaxSteps: 4}
	final, _, err := loop.Run([]Message{{Role: RoleUser, Content: "resolve"}})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !secondSawFail {
		t.Fatal("second step did not see the failing tool result in working memory")
	}
	if final != goodCode {
		t.Fatalf("final = %q, want repaired code", final)
	}
}
