package engine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"async-merge/internal/core/ai"
	"async-merge/internal/core/debounce"
	"async-merge/internal/core/engine/parser"
	"async-merge/internal/core/syntax"
	"async-merge/internal/core/ui"
)

func Run(args []string) error {
	startTime := time.Now()

	if len(args) < 3 {
		return fmt.Errorf("async-merge: usage: async-merge <base> <local> <master>")
	}

	baseFile := args[0]
	localFile := args[1]
	masterFile := args[2]

	if !syntax.IsSupportedLanguage(localFile) {
		ui.User("unsupported file type → deferring to standard Git")
		return fmt.Errorf("async-merge: unsupported file type; fallback to standard Git merge")
	}

	if err := ui.Init(localFile); err != nil {
		return fmt.Errorf("async-merge: error: init logging: %w", err)
	}
	defer ui.Close()

	ui.User(filepath.Base(localFile))
	ui.Filef("merge inputs: base=%s local=%s master=%s", baseFile, localFile, masterFile)

	baseBytes, localBytes, masterBytes, err := readMergeInputs(baseFile, localFile, masterFile)
	if err != nil {
		ui.Both(err.Error())
		return fmt.Errorf("async-merge: error: %w", err)
	}

	ui.User("  running structural merge...")
	ui.File("running mergiraf for structural resolution")

	cmd := exec.Command("mergiraf", "merge", baseFile, localFile, masterFile)
	output, err := cmd.CombinedOutput()
	ui.Filef("mergiraf completed with status: %v", err)

	if err == nil {
		if writeErr := os.WriteFile(localFile, output, 0644); writeErr != nil {
			return fmt.Errorf("async-merge: error: failed to write mergiraf output: %w", writeErr)
		}

		if !syntax.IsValidSyntax(string(output), localFile) {
			ui.Both("structural merge output failed syntax validation")
			return fmt.Errorf("async-merge: error: mergiraf output failed syntax validation")
		}

		ui.Userf("  done in %s", time.Since(startTime).Round(time.Second))
		return nil
	}

	tsParser := syntax.GetSitterParser(localFile)
	ui.File("mapping clean AST bounding boxes")

	var allBlocks []parser.CodeBlock
	var baseBlocks, localBlocks, masterBlocks []parser.CodeBlock

	baseBlocks, err = parser.MapCleanFile(tsParser, baseBytes)
	if err != nil {
		ui.Both(fmt.Sprintf("AST mapping failed for base: %v", err))
		return fmt.Errorf("async-merge: error: map base file: %w", err)
	}
	localBlocks, err = parser.MapCleanFile(tsParser, localBytes)
	if err != nil {
		ui.Both(fmt.Sprintf("AST mapping failed for local: %v", err))
		return fmt.Errorf("async-merge: error: map local file: %w", err)
	}
	masterBlocks, err = parser.MapCleanFile(tsParser, masterBytes)
	if err != nil {
		ui.Both(fmt.Sprintf("AST mapping failed for master: %v", err))
		return fmt.Errorf("async-merge: error: map master file: %w", err)
	}
	allBlocks = append(allBlocks, localBlocks...)
	allBlocks = append(allBlocks, masterBlocks...)

	contentStr := string(output)
	chunks := parser.ExtractChunks(contentStr, allBlocks)

	if len(chunks) == 0 {
		ui.Both("mergiraf failed but no conflict markers found")
		return fmt.Errorf("async-merge: error: mergiraf failed but no standard Git conflict markers were found")
	}

	ui.Userf("  structural merge failed → %d conflict(s) found", len(chunks))
	ui.Filef("extracted %d conflict chunk(s)", len(chunks))

	mergeKey := debounce.Key(contentStr)
	if err := debounce.CheckAndIncrement(mergeKey); err != nil {
		if errors.Is(err, debounce.ErrTooManyAttempts) {
			ui.Both(fmt.Sprintf("attempt cap reached (max %d in %s)", debounce.MaxAttempts, debounce.AttemptWindow))
			return fmt.Errorf("async-merge: too many attempts for this conflict; wait or change inputs")
		}
		return fmt.Errorf("async-merge: error: %w", err)
	}

	var resolvedStrings []string

	for i, chunk := range chunks {
		ui.Userf("  resolving  %d/%d  %s", i+1, len(chunks), chunk.Path)
		ui.Filef("conflict %d/%d scope=%s\n%s", i+1, len(chunks), chunk.Path, chunk.TargetCode)

		prompt := fmt.Sprintf(`You are an expert code merging engine. Your ONLY job is to resolve the diff3 Git conflict markers.

AST SCOPE / SEMANTIC LOCATION:
%s

Below is the exact surrounding code. The conflict block has been replaced by the comment "/* --- CONFLICT BLOCK TO REPLACE --- */".

<file_context>
%s
/* --- CONFLICT BLOCK TO REPLACE --- */
%s
</file_context>

Here is the RAW CONFLICT BLOCK:
<conflict_block>
%s
</conflict_block>

CRITICAL INSTRUCTIONS:
1. Synthesize the intended logic from the local and master branches, discarding the base.
2. Return ONLY the exact code that should be inserted in place of "/* --- CONFLICT BLOCK TO REPLACE --- */".
3. NO GIT MARKERS: Do not output <<<<<<<, |||||||, =======, or >>>>>>>.
4. AST AWARENESS: Look at the <file_context> below the conflict. If the class or method continues below, DO NOT output a closing bracket for it.
5. CONTEXT IS REFERENCE ONLY: Do not repeat lines from <file_context> in your output — only the replacement code for the conflict block.
6. NO MARKDOWN FORMATTING: Do not output %s.

`, chunk.Path, chunk.ContextBefore, chunk.ContextAfter, chunk.TargetCode, "```")

		var resolvedCode string
		var resolveErr error
		maxRetries := 3
		success := false

		for attempt := 1; attempt <= maxRetries; attempt++ {
			stepName := "waiting for language model"
			if attempt > 1 {
				stepName = fmt.Sprintf("retrying language model (%d/%d)", attempt, maxRetries)
				ui.Filef("LLM retry attempt %d/%d for conflict %d", attempt, maxRetries, i+1)
			}

			stopSpinner := ui.StartSpinner(stepName)
			resolvedCode, resolveErr = ai.ResolveWithLLM(prompt)
			stopSpinner("language model responded")

			if resolveErr != nil {
				ui.Filef("AI API error on conflict %d: %v", i+1, resolveErr)
				continue
			}

			success = true
			break
		}

		if !success {
			ui.Both(fmt.Sprintf("failed to resolve conflict %d/%d (%s)", i+1, len(chunks), chunk.Path))
			return fmt.Errorf("async-merge: error: failed to resolve conflict %d", i+1)
		}
		resolvedStrings = append(resolvedStrings, resolvedCode)
	}

	ui.User("  stitching and validating...")
	ui.File("stitching resolved blocks back into file")

	finalContent, applyErr := parser.ApplyResolutions(contentStr, chunks, resolvedStrings)
	if applyErr != nil {
		ui.Both(fmt.Sprintf("apply resolution failed: %v", applyErr))
		return fmt.Errorf("async-merge: error: %w", applyErr)
	}

	ui.Filef("final merged content:\n%s", finalContent)

	if !syntax.IsValidSyntax(finalContent, localFile) {
		ui.Both("final output failed syntax validation")
		return fmt.Errorf("async-merge: error: generated output failed final syntax validation")
	}

	expectedMembers := parser.UnionMemberKeys(baseBlocks, localBlocks, masterBlocks)
	missing, memberErr := parser.MissingMembers([]byte(finalContent), localFile, expectedMembers)
	if memberErr != nil {
		ui.Both(fmt.Sprintf("member validation error: %v", memberErr))
		return fmt.Errorf("async-merge: error: member validation failed: %w", memberErr)
	}
	if len(missing) > 0 {
		ui.Both(fmt.Sprintf("member validation failed: dropped %d member(s)", len(missing)))
		for _, m := range missing {
			ui.Filef("missing member: %s", m)
		}
		return fmt.Errorf("async-merge: error: merge dropped structural members: %s", parser.FormatMissingMembers(missing))
	}

	if err := os.WriteFile(localFile, []byte(finalContent), 0644); err != nil {
		return fmt.Errorf("async-merge: error: failed to write merged content: %w", err)
	}

	ui.Userf("  done in %s", time.Since(startTime).Round(time.Second))
	ui.Filef("merge result saved to %s", localFile)

	return nil
}

func RunGitMerge(args []string) int {
	return 0
}

func RunCLI(args []string) {
}
