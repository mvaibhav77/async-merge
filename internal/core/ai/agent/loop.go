package agent

import (
	"fmt"
	"strings"
)

const defaultMaxSteps = 8

// Loop owns the execution cage: model step → tools → append to memory →
// repeat until success or fail closed (step cap).
//
// Phase B1: success = model returned a final answer (no tool calls).
// Phase B3: if Plan is set, success also requires plan symbols present.
type Loop struct {
	Model    Model
	Tools    []Tool
	MaxSteps int

	// Plan, when set, is checked after a candidate final answer. Missing
	// symbols are fed back as a user message so the loop continues (soft).
	Plan *Plan
}

// Run starts from messages (working memory) and returns the final answer
// plus the full history. Hitting MaxSteps is fail closed: error, empty final.
func (l *Loop) Run(messages []Message) (final string, history []Message, err error) {
	if l.Model == nil {
		return "", messages, fmt.Errorf("agent: Model is required")
	}
	max := l.MaxSteps
	if max <= 0 {
		max = defaultMaxSteps
	}
	history = append([]Message(nil), messages...)

	for step := 0; step < max; step++ {
		result, stepErr := l.Model.Step(history, l.Tools)
		if stepErr != nil {
			return "", history, fmt.Errorf("agent: model step %d: %w", step+1, stepErr)
		}

		history = append(history, Message{
			Role:      RoleAssistant,
			Content:   result.Content,
			ToolCalls: result.ToolCalls,
		})

		if !result.Final() {
			for _, call := range result.ToolCalls {
				history = append(history, RunToolCall(l.Tools, call))
			}
			continue
		}

		// Candidate final: enforce plan success criteria before accepting.
		if miss := planMissMessage(l.Plan, result.Content); miss != "" {
			history = append(history, Message{Role: RoleUser, Content: miss})
			continue
		}

		return result.Content, history, nil
	}

	// Fail closed: step cap (a reason for fail closed, not a separate stop type).
	return "", history, fmt.Errorf("agent: exceeded max steps (%d)", max)
}

func planMissMessage(plan *Plan, code string) string {
	if plan == nil {
		return ""
	}
	missing := plan.Missing(code)
	if len(missing) == 0 {
		return ""
	}
	return fmt.Sprintf(
		"Plan check failed: the answer is missing required symbols: %s. Keep them and try again.",
		strings.Join(missing, ", "),
	)
}
