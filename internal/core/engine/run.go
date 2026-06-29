package engine

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	"async-merge/internal/core/ai"
	"async-merge/internal/core/cache"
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

	if syntax.IsLockFile(baseFile) || syntax.IsLockFile(localFile) || syntax.IsLockFile(masterFile) {
		ui.LogInfo("skipping AI merge for lockfile; deferring to standard Git")
		return fmt.Errorf("async-merge: lockfile detected; fallback to standard Git merge")
	}

	// CRITICAL: Read pristine files BEFORE Mergiraf potentially corrupts them with conflict markers
	baseBytes, _ := os.ReadFile(baseFile)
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
	var baseBlocks, localBlocks, masterBlocks []parser.CodeBlock
	tsParser := syntax.GetSitterParser(localFile)
	
	if tsParser != nil {
		ui.LogInfo("language supported: mapping clean AST bounding boxes")
		baseBlocks, _ = parser.MapCleanFile(tsParser, baseBytes)
		localBlocks, _ = parser.MapCleanFile(tsParser, localBytes)
		masterBlocks, _ = parser.MapCleanFile(tsParser, masterBytes)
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

	// // print mergiraf output
	// ui.LogInfo(fmt.Sprintf("Mergiraf Output:\n%s", contentStr))

	// // testing chunks resolutions
	// for i, chunk := range chunks {
	// 	ui.LogInfo(fmt.Sprintf("resolving conflict %d/%d (Scope: %s)", i+1, len(chunks), chunk.Path))
	// 	ui.LogInfo(fmt.Sprintf("Conflict Block:\n%s", chunk.TargetCode))
	// }

	// return nil;

	for i, chunk := range chunks {
		ui.LogInfo(fmt.Sprintf("resolving conflict %d/%d (Scope: %s)", i+1, len(chunks), chunk.Path))

		// print original conflict block
		ui.LogInfo(fmt.Sprintf("Conflict Block:\n%s", chunk.TargetCode))	

		initialPrompt := fmt.Sprintf(`You are an expert code merging engine. Your ONLY job is to resolve the diff3 Git conflict markers.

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
	finalContent, applyErr := parser.ApplyResolutions(contentStr, chunks, resolvedStrings)
	if applyErr != nil {
		ui.LogInfo(fmt.Sprintf("apply resolution failed: %v", applyErr))
		return fmt.Errorf("async-merge: error: %w", applyErr)
	}

	// print final content
	ui.LogInfo(fmt.Sprintf("Final Merged Content:\n%s", finalContent))

	ui.LogInfo("validating final generated output")
	if !syntax.IsValidSyntax(finalContent, localFile) {
		// If stitching fails, we trigger a massive failure alert.
		ui.LogInfo("--- FINAL SYNTAX VALIDATION FAILED ---")
		return fmt.Errorf("async-merge: error: generated output failed final syntax validation")
	}

	if tsParser != nil {
		expectedMembers := parser.UnionMemberKeys(baseBlocks, localBlocks, masterBlocks)
		missing, memberErr := parser.MissingMembers([]byte(finalContent), localFile, expectedMembers)
		if memberErr != nil {
			return fmt.Errorf("async-merge: error: member validation failed: %w", memberErr)
		}
		if len(missing) > 0 {
			ui.LogInfo(fmt.Sprintf("--- MEMBER VALIDATION FAILED: dropped %d member(s) ---", len(missing)))
			for _, m := range missing {
				ui.LogInfo(fmt.Sprintf("missing member: %s", m))
			}
			return fmt.Errorf("async-merge: error: merge dropped structural members: %s", parser.FormatMissingMembers(missing))
		}
		ui.LogInfo("structural member validation passed")
	}

	ui.LogInfo("writing resolved merge result")
	if err := os.WriteFile(localFile, []byte(finalContent), 0644); err != nil {
		return fmt.Errorf("async-merge: error: failed to write merged content: %w", err)
	}

	ui.LogInfo(fmt.Sprintf("merge result saved to %s", localFile))
	
	// Print the time taken for the operation
	duration := time.Since(startTime)
	ui.LogInfo(fmt.Sprintf("merge operation completed in %v", duration))
	
	return nil
}

func RunGitMerge(args []string) int {
	return 0
}

func RunCLI(args []string) {
}