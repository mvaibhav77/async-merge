package engine

import (
	"fmt"
	"os/exec"

	"async-merge/internal/core/ai"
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
}

func DefaultOptions() Options {
	return Options{
		Resolver:        ai.DefaultResolver,
		StructuralMerge: runMergiraf,
		SkipDebounce:    false,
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
