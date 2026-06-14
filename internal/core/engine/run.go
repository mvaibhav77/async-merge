package engine

import (
	"fmt"
	"os"
	"os/exec"

	"async-merge/internal/core/ai"
	"async-merge/internal/core/syntax"
	"async-merge/internal/core/ui"
)

func Run(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("async-merge: usage: async-merge <base> <local> <master>")
	}

	baseFile := args[0]
	localFile := args[1]
	masterFile := args[2]

	if syntax.IsLockFile(baseFile) || syntax.IsLockFile(localFile) || syntax.IsLockFile(masterFile) {
		ui.LogInfo("skipping AI merge for lockfile; deferring to standard Git")
		return fmt.Errorf("async-merge: lockfile detected; fallback to standard Git merge")
	}

	ui.LogInfo(fmt.Sprintf("processing merge for %s, %s, and %s", baseFile, localFile, masterFile))
	ui.LogInfo("running mergiraf for structural resolution")

	cmd := exec.Command("mergiraf", "merge", baseFile, localFile, masterFile)
	output, err := cmd.CombinedOutput()
	ui.LogInfo(fmt.Sprintf("mergiraf completed with status: %v", err))

	if err == nil {
		if writeErr := os.WriteFile(localFile, output, 0644); writeErr != nil {
			return fmt.Errorf("async-merge: error: failed to write mergiraf output: %w", writeErr)
		}

		if !syntax.IsValidSyntax(string(output), localFile) {
			return fmt.Errorf("async-merge: error: mergiraf output failed syntax validation")
		}

		ui.LogInfo("structural merge resolved successfully")
		return nil
	}

	ui.LogInfo("structural merge required semantic resolution")

	prompt := fmt.Sprintf(`You are a strict code merging engine. Resolve the Git conflict markers (<<<<<<<, =======, >>>>>>>) in this file.
Keep the logic from BOTH branches.
Output ONLY the valid, merged code inside <merged> tags. Do not explain.

<file>
%s
</file>

<merged>
`, string(output))

	ui.LogInfo("requesting semantic resolution from language model")
	stopSpinner := ui.StartSpinner("waiting for language model response")
	resolvedCode, resolveErr := ai.ResolveWithLLM(prompt)
	stopSpinner("language model response received")
	if resolveErr != nil {
		return fmt.Errorf("async-merge: error: language model resolution failed: %w", resolveErr)
	}

	ui.LogInfo("validating generated output")
	if !syntax.IsValidSyntax(resolvedCode, localFile) {
		return fmt.Errorf("async-merge: error: generated output failed syntax validation")
	}

	ui.LogInfo("writing resolved merge result")
	if err := os.WriteFile(localFile, []byte(resolvedCode), 0644); err != nil {
		return fmt.Errorf("async-merge: error: failed to write merged content: %w", err)
	}

	ui.LogInfo(fmt.Sprintf("merge result saved to %s", localFile))
	return nil
}

func RunGitMerge(args []string) int {
    // 1. Run mergiraf
    // 2. Fall back to LLM if needed
    // 3. Return exit code (0 or 1)
    return 0
}

func RunCLI(args []string) {
    // Parse flags, handle "install" command, change default models, etc.
}