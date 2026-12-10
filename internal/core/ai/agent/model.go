package agent

import "fmt"

// Model takes working memory + tools and returns the next move.
type Model interface {
	Step(messages []Message, tools []Tool) (StepResult, error)
}

// ScriptedModel returns pre-recorded steps in order. Phase B1 uses this
// so we can test the loop with no network / no real LLM.
type ScriptedModel struct {
	steps []StepResult
	i     int
	// OnStep lets tests inspect the messages the loop passed in.
	OnStep func(stepIndex int, messages []Message)
}

// NewScriptedModel builds a model that yields steps in order.
func NewScriptedModel(steps ...StepResult) *ScriptedModel {
	return &ScriptedModel{steps: steps}
}

func (m *ScriptedModel) Step(messages []Message, _ []Tool) (StepResult, error) {
	if m.OnStep != nil {
		m.OnStep(m.i, messages)
	}
	if m.i >= len(m.steps) {
		return StepResult{}, fmt.Errorf("scripted model: no more steps (called %d times, have %d)", m.i+1, len(m.steps))
	}
	out := m.steps[m.i]
	m.i++
	return out, nil
}

// StepsUsed returns how many scripted replies have been consumed.
func (m *ScriptedModel) StepsUsed() int {
	return m.i
}
