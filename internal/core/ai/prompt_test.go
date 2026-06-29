package ai

import (
	"strings"
	"testing"
)

func TestBuildChunkPrompt_PreservesWorkingInstructions(t *testing.T) {
	p := BuildChunkPrompt("method_definition foo", "before\n", "after\n", "<<<<<<<")

	for _, want := range []string{
		"method_definition foo",
		"AST AWARENESS",
		"CONTEXT IS REFERENCE ONLY",
		"<<<<<<<",
		"CONFLICT BLOCK TO REPLACE",
	} {
		if !strings.Contains(p, want) {
			t.Fatalf("prompt missing %q", want)
		}
	}
}

func TestSystemPrompt_Unchanged(t *testing.T) {
	p := SystemPrompt()
	if !strings.Contains(p, "<merged>") {
		t.Fatal("system prompt should still request merged tags")
	}
	if !strings.Contains(p, "BOTH branches") {
		t.Fatal("system prompt should keep both-branches instruction")
	}
}
