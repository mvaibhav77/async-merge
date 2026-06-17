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

	// Initial prompt
	prompt := fmt.Sprintf(`You are a strict code merging engine. Resolve the Git conflict markers (<<<<<<<, =======, >>>>>>>) in this file.
Keep the logic from BOTH branches.
Output ONLY the valid, merged code inside <merged> tags. Do not explain.

<file>
%s
</file>

<merged>
`, string(output))

	var resolvedCode string
	var resolveErr error
	maxRetries := 3
	success := false

	// ==========================================
	// THE AGENTIC SYNTAX LOOP (SELF-HEALING)
	// ==========================================
	for attempt := 1; attempt <= maxRetries; attempt++ {
		stepName := "requesting semantic resolution from language model"
		if attempt > 1 {
			stepName = fmt.Sprintf("syntax error detected. requesting self-healing fix (attempt %d/%d)", attempt, maxRetries)
		}

		ui.LogInfo(stepName)
		stopSpinner := ui.StartSpinner("waiting for language model response")
		resolvedCode, resolveErr = ai.ResolveWithLLM(prompt)
		stopSpinner("language model response received")

		if resolveErr != nil {
			ui.LogInfo(fmt.Sprintf("AI API error: %v", resolveErr))
			continue // If the API flakes, loop around and try the same prompt again
		}

		ui.LogInfo("validating generated output")
		if syntax.IsValidSyntax(resolvedCode, localFile) {
			success = true
			break // Validation passed, break out of the loop
		}

		// Validation failed! Update the prompt to force the LLM to fix its own broken output
		prompt = fmt.Sprintf(`You previously generated merged code that contained SYNTAX ERRORS (e.g., missing brackets, hanging blocks, or invalid logic).
Please carefully review the broken code below, fix the syntax errors, and return the ENTIRE corrected file.

Output ONLY the valid, corrected code inside <merged> tags. Do not explain.

<broken_code>
%s
</broken_code>

<merged>
`, resolvedCode)
	}

	// If we exhausted all retries and it's still broken
	if !success {
		return fmt.Errorf("async-merge: error: generated output failed syntax validation after %d attempts", maxRetries)
	}

	// ==========================================
	// FINAL WRITE
	// ==========================================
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