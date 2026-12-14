package agent

import (
	"strings"
	"testing"
)

func TestLoop_ToolResultStaysInWorkingMemory(t *testing.T) {
	echo := Tool{
		Name:        "echo",
		Description: "echoes arguments",
		Run: func(args string) (string, error) {
			return "tool-saw:" + args, nil
		},
	}

	model := NewScriptedModel(
		StepResult{
			Content: "need a tool",
			ToolCalls: []ToolCall{
				{ID: "c1", Name: "echo", Arguments: `{"text":"hello"}`},
			},
		},
		StepResult{Content: "<merged>final code</merged>"},
	)

	var sawToolResult bool
	model.OnStep = func(stepIndex int, messages []Message) {
		if stepIndex != 1 {
			return
		}
		for _, m := range messages {
			if m.Role == RoleTool && strings.Contains(m.Content, "tool-saw:") {
				sawToolResult = true
				if m.ToolCallID != "c1" {
					t.Errorf("tool message ToolCallID = %q, want c1", m.ToolCallID)
				}
			}
		}
	}

	loop := &Loop{Model: model, Tools: []Tool{echo}, MaxSteps: 4}
	final, history, err := loop.Run([]Message{
		{Role: RoleSystem, Content: "resolve conflicts"},
		{Role: RoleUser, Content: "fix this hunk"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if final != "<merged>final code</merged>" {
		t.Fatalf("final = %q", final)
	}
	if !sawToolResult {
		t.Fatal("second model step did not see the tool result in working memory")
	}
	if model.StepsUsed() != 2 {
		t.Fatalf("StepsUsed = %d, want 2", model.StepsUsed())
	}
	if len(history) < 5 {
		t.Fatalf("history length = %d, want at least 5", len(history))
	}
}

func TestLoop_VerifyFinalSoftContinue(t *testing.T) {
	model := NewScriptedModel(
		StepResult{Content: "bad"},
		StepResult{Content: "good"},
	)
	loop := &Loop{
		Model:    model,
		MaxSteps: 4,
		VerifyFinal: func(code string) string {
			if code != "good" {
				return "not good yet"
			}
			return ""
		},
	}
	final, _, err := loop.Run([]Message{{Role: RoleUser, Content: "go"}})
	if err != nil {
		t.Fatal(err)
	}
	if final != "good" {
		t.Fatalf("final = %q", final)
	}
	if model.StepsUsed() != 2 {
		t.Fatalf("StepsUsed = %d", model.StepsUsed())
	}
}

func TestLoop_MaxStepsFailClosed(t *testing.T) {
	model := NewScriptedModel(
		StepResult{
			Content:   "call again",
			ToolCalls: []ToolCall{{ID: "1", Name: "noop", Arguments: "{}"}},
		},
		StepResult{
			Content:   "call again",
			ToolCalls: []ToolCall{{ID: "2", Name: "noop", Arguments: "{}"}},
		},
		StepResult{
			Content:   "call again",
			ToolCalls: []ToolCall{{ID: "3", Name: "noop", Arguments: "{}"}},
		},
	)
	noop := Tool{
		Name: "noop",
		Run:  func(string) (string, error) { return "ok", nil },
	}
	loop := &Loop{Model: model, Tools: []Tool{noop}, MaxSteps: 2}
	final, _, err := loop.Run([]Message{{Role: RoleUser, Content: "go"}})
	if err == nil {
		t.Fatal("expected max-steps fail closed error")
	}
	if !strings.Contains(err.Error(), "max steps") {
		t.Fatalf("error = %v, want max steps", err)
	}
	if final != "" {
		t.Fatalf("final should be empty on fail closed, got %q", final)
	}
}
