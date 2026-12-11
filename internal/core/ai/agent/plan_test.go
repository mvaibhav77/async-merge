package agent

import (
	"strings"
	"testing"
)

func TestPlan_Missing(t *testing.T) {
	p := Plan{KeepOurs: []string{"retry"}, KeepTheirs: []string{"timeout"}}
	missing := p.Missing("function retry() {}")
	if len(missing) != 1 || missing[0] != "timeout" {
		t.Fatalf("Missing = %v", missing)
	}
	if got := p.Missing("retry and timeout"); len(got) != 0 {
		t.Fatalf("expected none missing, got %v", got)
	}
}

func TestPlan_Summary(t *testing.T) {
	p := Plan{KeepOurs: []string{"retry"}, KeepTheirs: []string{"timeout"}}
	got := p.Summary()
	if got != "kept retry from ours, timeout from theirs" {
		t.Fatalf("Summary = %q", got)
	}
}

func TestLoop_PlanDroppedSymbolContinues(t *testing.T) {
	plan := Plan{KeepOurs: []string{"retry"}, KeepTheirs: []string{"timeout"}}

	model := NewScriptedModel(
		// First final answer drops timeout
		StepResult{Content: "function retry() { return 1; }"},
		// After plan check feedback, include both
		StepResult{Content: "function retry() { return timeout(1); }"},
	)

	var sawPlanFeedback bool
	model.OnStep = func(stepIndex int, messages []Message) {
		if stepIndex != 1 {
			return
		}
		for _, m := range messages {
			if m.Role == RoleUser && strings.Contains(m.Content, "Plan check failed") &&
				strings.Contains(m.Content, "timeout") {
				sawPlanFeedback = true
			}
		}
	}

	loop := &Loop{
		Model:    model,
		Plan:     &plan,
		MaxSteps: 4,
	}
	msgs := []Message{
		{Role: RoleSystem, Content: "merge"},
		{Role: RoleUser, Content: "conflict hunk"},
		PlanMessage(plan),
	}
	final, _, err := loop.Run(msgs)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !sawPlanFeedback {
		t.Fatal("second step did not see plan-check feedback")
	}
	if !strings.Contains(final, "retry") || !strings.Contains(final, "timeout") {
		t.Fatalf("final missing symbols: %q", final)
	}
	if model.StepsUsed() != 2 {
		t.Fatalf("StepsUsed = %d, want 2", model.StepsUsed())
	}
}
