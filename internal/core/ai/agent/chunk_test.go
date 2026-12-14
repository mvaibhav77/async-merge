package agent

import (
	"strings"
	"testing"
)

func TestResolveChunk_ScriptedWithFileMemory(t *testing.T) {
	conflict := `<<<<<<< ours
function retry() { return 1; }
=======
function timeout() { return 2; }
>>>>>>> theirs
`
	mem := &FileMemory{}
	model := NewScriptedModel(
		StepResult{Content: "function retry() { return 1; }"},
		StepResult{Content: "function retry() { return timeout(1); }\n"},
	)

	code, err := ResolveChunk(ChunkInput{
		Prompt:     "resolve this conflict",
		TargetCode: conflict,
		Filename:   "x.ts",
		Memory:     mem,
		Model:      model,
		MaxSteps:   4,
	})
	if err != nil {
		t.Fatalf("ResolveChunk: %v", err)
	}
	if !strings.Contains(code, "retry") || !strings.Contains(code, "timeout") {
		t.Fatalf("code = %q", code)
	}
	if len(mem.Decisions) != 1 {
		t.Fatalf("decisions = %v", mem.Decisions)
	}
	if !strings.Contains(mem.Decisions[0], "retry") || !strings.Contains(mem.Decisions[0], "timeout") {
		t.Fatalf("decision = %q", mem.Decisions[0])
	}
}
