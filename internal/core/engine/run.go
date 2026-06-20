package engine

import (
	"fmt"
	"os"
	"os/exec"

	"async-merge/internal/core/ai"
	"async-merge/internal/core/cache"
	"async-merge/internal/core/engine/parser"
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

	// CRITICAL: Read pristine files BEFORE Mergiraf potentially corrupts them with conflict markers
	localBytes, _ := os.ReadFile(localFile)
	masterBytes, _ := os.ReadFile(masterFile)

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

	// ==========================================
	// STEP 1: THE BRAIN (AST MAPPING)
	// ==========================================
	var allBlocks []parser.CodeBlock
	tsParser := syntax.GetSitterParser(localFile)
	
	if tsParser != nil {
		ui.LogInfo("language supported: mapping clean AST bounding boxes")
		localBlocks, _ := parser.MapCleanFile(tsParser, localBytes)
		masterBlocks, _ := parser.MapCleanFile(tsParser, masterBytes)
		allBlocks = append(allBlocks, localBlocks...)
		allBlocks = append(allBlocks, masterBlocks...)
	} else {
		ui.LogInfo("unstructured file: defaulting to textual text-chunking")
	}

	// ==========================================
	// STEP 2: THE MUSCLE (SURGICAL EXTRACTION)
	// ==========================================
	contentStr := string(output)
	chunks := parser.ExtractChunks(contentStr, allBlocks)

	if len(chunks) == 0 {
		return fmt.Errorf("async-merge: error: mergiraf failed but no standard Git conflict markers were found")
	}

	ui.LogInfo(fmt.Sprintf("extracted %d conflict chunk(s) for AI resolution", len(chunks)))

	// print contentStr
	// ui.LogInfo(fmt.Sprintf("Merged Content:\n%s", contentStr))

	// print chunks
	// for i, chunk := range chunks {
	// 	ui.LogInfo(fmt.Sprintf("Conflict %d:\n%s", i+1, chunk.TargetCode))
	// }


	// ==========================================
	// STEP 3: THE SURGICAL STRIKE (PER CHUNK)
	// ==========================================
	var resolvedStrings []string

	for i, chunk := range chunks {
		ui.LogInfo(fmt.Sprintf("resolving conflict %d/%d (Scope: %s)", i+1, len(chunks), chunk.Path))

		initialPrompt := fmt.Sprintf(`You are an expert code merging engine resolving a Git conflict.
Your goal is to cleanly SYNTHESIZE the conflicting lines, NOT just stack them on top of each other.

CURRENT LOCATION: %s

READ-ONLY CONTEXT BEFORE:
%s

CONFLICT TO RESOLVE (Rewrite and return ONLY this exact section):
%s

READ-ONLY CONTEXT AFTER:
%s

CRITICAL INSTRUCTIONS:
1. Analyze the intent of BOTH branches. If they modify the same function call, variable, or statement, SYNTHESIZE them into a single, clean implementation. 
2. DO NOT output duplicate lines (e.g., do not return three different logger calls if they represent the same event). Combine their parameters and logic.
3. Output ONLY the resolved, merged code that replaces the conflict block. DO NOT output any of the Read-Only context lines.
4. Output the raw, valid code inside <merged> tags. Do not explain.

<merged>
`, chunk.Path, chunk.ContextBefore, chunk.TargetCode, chunk.ContextAfter)

		prompt := initialPrompt
		var resolvedCode string
		var resolveErr error
		maxRetries := 3
		success := false
		wasCached := false

		if true {
			for attempt := 1; attempt <= maxRetries; attempt++ {
				if attempt == 1 {
					if cachedCode, hit := cache.Get(initialPrompt); hit {
						ui.LogInfo("cache hit! using deterministic previous resolution")
						resolvedCode = cachedCode
						wasCached = true
						success = true // Assume cache is valid code
						break
					}
				}

				if !wasCached {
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
						continue
					}
				}

				// Since we chunked it, we can't easily validate isolated syntax until we stitch it.
				// We will rely on the final file validation for safety.
				success = true
				if !wasCached {
					_ = cache.Set(initialPrompt, resolvedCode)
				}
				break
			}
		}

		if !success {
			return fmt.Errorf("async-merge: error: failed to resolve conflict %d", i+1)
		}
		resolvedStrings = append(resolvedStrings, resolvedCode)
	}

	// ==========================================
	// STEP 4: PURE STITCHING & FINAL VALIDATION
	// ==========================================
	ui.LogInfo("stitching resolved blocks back into file")
	finalContent := parser.ApplyResolutions(contentStr, chunks, resolvedStrings)

	// print final content
	ui.LogInfo(fmt.Sprintf("Final Merged Content:\n%s", finalContent))

	ui.LogInfo("validating final generated output")
	if !syntax.IsValidSyntax(finalContent, localFile) {
		// If stitching fails, we trigger a massive failure alert.
		ui.LogInfo("--- FINAL SYNTAX VALIDATION FAILED ---")
		return fmt.Errorf("async-merge: error: generated output failed final syntax validation")
	}

	ui.LogInfo("writing resolved merge result")
	if err := os.WriteFile(localFile, []byte(finalContent), 0644); err != nil {
		return fmt.Errorf("async-merge: error: failed to write merged content: %w", err)
	}

	ui.LogInfo(fmt.Sprintf("merge result saved to %s", localFile))
	return nil
}

func RunGitMerge(args []string) int {
	return 0
}

func RunCLI(args []string) {
}