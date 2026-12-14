package agent

import "fmt"

const defaultChunkMaxSteps = 6

// ChunkInput is one conflict for the agent path.
type ChunkInput struct {
	Prompt     string
	TargetCode string // raw conflict block (for PlanFromConflict)
	Filename   string
	Memory     *FileMemory
	Model      Model
	MaxSteps   int
}

// ResolveChunk runs the agent loop for one conflict: file memory → plan →
// tools → verify. On success it Remember()s the plan summary into Memory.
func ResolveChunk(in ChunkInput) (string, error) {
	if in.Model == nil {
		return "", fmt.Errorf("agent: Model is required")
	}
	if in.Memory == nil {
		in.Memory = &FileMemory{}
	}
	max := in.MaxSteps
	if max <= 0 {
		max = defaultChunkMaxSteps
	}

	plan := PlanFromConflict(in.TargetCode)
	msgs := []Message{
		{Role: RoleSystem, Content: "You are an expert strict code merging engine."},
		{Role: RoleUser, Content: in.Prompt},
	}
	msgs = WithFileMemory(msgs, in.Memory)
	if len(plan.AllSymbols()) > 0 {
		msgs = append(msgs, PlanMessage(plan))
	}

	filename := in.Filename
	tools := []Tool{ValidateSyntaxTool(filename)}

	// Syntax on a surgical fragment is unreliable; the engine still validates
	// the full stitched file. The model may call validate_syntax as a tool.
	var planPtr *Plan
	if len(plan.AllSymbols()) > 0 {
		planPtr = &plan
	}
	loop := &Loop{
		Model:    in.Model,
		Tools:    tools,
		MaxSteps: max,
		Plan:     planPtr,
	}

	final, _, err := loop.Run(msgs)
	if err != nil {
		return "", err
	}
	in.Memory.Remember(plan.Summary())
	return final, nil
}
