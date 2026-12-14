package engine

import (
	"fmt"
	"os/exec"

	"async-merge/internal/core/ai"
	"async-merge/internal/core/ai/agent"
)

// StructuralMergeFunc runs a structural merge (normally mergiraf).
// On success (err == nil), output is the clean merged file.
// On failure (err != nil), output may still contain conflict markers for LLM fallback.
type StructuralMergeFunc func(baseFile, localFile, masterFile string) (output []byte, err error)

// Options configures a merge run. Zero values use production defaults.
type Options struct {
	Resolver        ai.Resolver
	StructuralMerge StructuralMergeFunc
	SkipDebounce    bool

	// UseAgent runs the agent loop per chunk instead of one-shot Resolve.
	// DefaultOptions sets this from ASYNC_MERGE_AGENT=1.
	UseAgent bool

	// AgentModel is used when UseAgent is true. Nil → ResolveModel over Resolver.
	AgentModel agent.Model
}

func DefaultOptions() Options {
	return Options{
		Resolver:        ai.DefaultResolver,
		StructuralMerge: runMergiraf,
		SkipDebounce:    false,
		UseAgent:        agent.Enabled(),
	}
}

func (o Options) withDefaults() Options {
	if o.Resolver == nil {
		o.Resolver = ai.DefaultResolver
	}
	if o.StructuralMerge == nil {
		o.StructuralMerge = runMergiraf
	}
	return o
}

func runMergiraf(baseFile, localFile, masterFile string) ([]byte, error) {
	if _, err := exec.LookPath("mergiraf"); err != nil {
		return nil, fmt.Errorf("mergiraf not found on PATH: %w", err)
	}
	cmd := exec.Command("mergiraf", "merge", baseFile, localFile, masterFile)
	return cmd.CombinedOutput()
}
