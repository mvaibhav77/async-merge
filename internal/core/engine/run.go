package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"async-merge/internal/core/ai"
	"async-merge/internal/core/ai/agent"
	"async-merge/internal/core/debounce"
	"async-merge/internal/core/engine/parser"
	"async-merge/internal/core/syntax"
	"async-merge/internal/core/ui"
)

// Run is the production entrypoint (mergiraf + default LLM).
func Run(args []string) error {
	return RunWith(args, DefaultOptions())
}

// RunWith executes the merge pipeline with injectable dependencies (for tests).
func RunWith(args []string, opts Options) error {
	opts = opts.withDefaults()
	startTime := time.Now()

	if len(args) < 3 {
		return fmt.Errorf("async-merge: usage: async-merge <base> <local> <master> [pathname]")
	}

	baseFile := args[0]
	localFile := args[1]
	masterFile := args[2]
	// Git merge drivers get extension-less temp files for %O/%A/%B; %P is the
	// real worktree path and must be used for language detection / parsers.
	langPath := localFile
	if len(args) >= 4 && args[3] != "" {
		langPath = args[3]
	}

	if !syntax.IsSupportedLanguage(langPath) {
		ui.User("unsupported file type → deferring to standard Git")
		return fmt.Errorf("async-merge: unsupported file type; fallback to standard Git merge")
	}

	if err := ui.Init(langPath); err != nil {
		return fmt.Errorf("async-merge: error: init logging: %w", err)
	}
	defer ui.Close()

	ui.User(filepath.Base(langPath))
	ui.Filef("merge inputs: base=%s local=%s master=%s lang=%s", baseFile, localFile, masterFile, langPath)

	baseBytes, localBytes, masterBytes, err := readMergeInputs(baseFile, localFile, masterFile)
	if err != nil {
		ui.Both(err.Error())
		return fmt.Errorf("async-merge: error: %w", err)
	}

	ui.User("  running structural merge...")
	ui.File("running mergiraf for structural resolution")

	output, err := opts.StructuralMerge(baseFile, localFile, masterFile)
	ui.Filef("mergiraf completed with status: %v", err)

	if err == nil {
		if writeErr := os.WriteFile(localFile, output, 0644); writeErr != nil {
			return fmt.Errorf("async-merge: error: failed to write mergiraf output: %w", writeErr)
		}

		if ok, issue := syntax.ValidateSyntax(string(output), langPath); !ok {
			reportSyntaxFailure("structural merge output failed syntax validation", issue)
			return fmt.Errorf("async-merge: error: mergiraf output failed syntax validation")
		}

		ui.Userf("  done in %s", time.Since(startTime).Round(time.Second))
		return nil
	}

	tsParser := syntax.GetSitterParser(langPath)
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

	if !opts.SkipDebounce {
		mergeKey := debounce.Key(contentStr)
		if err := debounce.CheckAndIncrement(mergeKey); err != nil {
			if errors.Is(err, debounce.ErrTooManyAttempts) {
				ui.Both(fmt.Sprintf("attempt cap reached (max %d in %s)", debounce.MaxAttempts, debounce.AttemptWindow))
				return fmt.Errorf("async-merge: too many attempts for this conflict; wait or change inputs")
			}
			return fmt.Errorf("async-merge: error: %w", err)
		}
	}

	var resolvedStrings []string
	fileMem := &agent.FileMemory{}
	agentModel := opts.AgentModel
	if opts.UseAgent && agentModel == nil {
		agentModel = &agent.ResolveModel{Resolve: opts.Resolver.Resolve}
	}
	if opts.UseAgent {
		ui.User("  agent mode on (ASYNC_MERGE_AGENT=1)")
		ui.File("resolving conflicts with agent loop")
	}

	for i, chunk := range chunks {
		ui.Userf("  resolving  %d/%d  %s", i+1, len(chunks), chunk.Path)
		ui.Filef("conflict %d/%d scope=%s\n%s", i+1, len(chunks), chunk.Path, chunk.TargetCode)

		prompt := ai.BuildChunkPrompt(chunk.Path, chunk.ContextBefore, chunk.ContextAfter, chunk.TargetCode)

		stopSpinner := ui.StartSpinner("waiting for language model")
		var resolvedCode string
		var resolveErr error
		if opts.UseAgent {
			resolvedCode, resolveErr = agent.ResolveChunk(agent.ChunkInput{
				Prompt:     prompt,
				TargetCode: chunk.TargetCode,
				Filename:   langPath,
				Memory:     fileMem,
				Model:      agentModel,
			})
		} else {
			resolvedCode, resolveErr = opts.Resolver.Resolve(prompt)
		}
		doneMsg := "language model responded"
		if opts.UseAgent {
			doneMsg = "agent loop finished"
		}
		if ai.ShowModelInUI() {
			if info := ai.FormatLastUsedModel(); info != "" {
				doneMsg = fmt.Sprintf("%s (%s)", doneMsg, info)
			}
		}
		stopSpinner(doneMsg)

		if resolveErr != nil {
			reportChunkFailure(i, len(chunks), chunk, resolveErr)
			return fmt.Errorf("async-merge: error: failed to resolve conflict %d/%d (%s): %w",
				i+1, len(chunks), chunk.Path, resolveErr)
		}
		resolvedStrings = append(resolvedStrings, resolvedCode)
	}

	ui.User("  stitching and validating...")
	ui.File("stitching resolved blocks back into file")

	finalContent, applyErr := parser.ApplyResolutions(contentStr, chunks, resolvedStrings)
	if applyErr != nil {
		ui.Userf("error: apply resolution failed after %d conflict(s)", len(chunks))
		ui.User("  hint: no changes written")
		ui.Both(fmt.Sprintf("apply resolution failed: %v", applyErr))
		return fmt.Errorf("async-merge: error: %w", applyErr)
	}

	ui.Filef("final merged content:\n%s", finalContent)

	if ok, issue := syntax.ValidateSyntax(finalContent, langPath); !ok {
		reportSyntaxFailure("final output failed syntax validation", issue)
		ui.Userf("  hint: all %d conflict(s) were resolved; no changes written", len(chunks))
		return fmt.Errorf("async-merge: error: generated output failed final syntax validation")
	}

	expectedMembers := parser.UnionMemberKeys(baseBlocks, localBlocks, masterBlocks)
	missing, memberErr := parser.MissingMembers([]byte(finalContent), langPath, expectedMembers)
	if memberErr != nil {
		ui.Both(fmt.Sprintf("member validation error: %v", memberErr))
		return fmt.Errorf("async-merge: error: member validation failed: %w", memberErr)
	}
	if len(missing) > 0 {
		ui.Userf("error: member validation failed (%d member(s) dropped)", len(missing))
		ui.Userf("  hint: all %d conflict(s) were resolved; no changes written", len(chunks))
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

// RunGitMerge is the Git merge-driver entrypoint.
// args are Git's %O %A %B [%P] (base, current, other, optional pathname) without
// the program name. Configure as: git-async-driver %O %A %B %P
// Returns 0 on success, 1 on any failure (fail-closed so Git keeps conflict markers).
// LLM credentials are BYOK via process environment (no .env autoload in the driver).
func RunGitMerge(args []string) int {
	return runGitMerge(args, Run)
}

func runGitMerge(args []string, merge func([]string) error) int {
	if len(args) < 3 {
		fmt.Fprintln(os.Stderr, "async-merge: git driver usage: <base> <local> <other> [pathname]")
		return 1
	}
	n := 3
	if len(args) >= 4 {
		n = 4
	}
	if err := merge(args[:n]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func RunCLI(args []string) {
}

func reportChunkFailure(index, total int, chunk parser.ConflictChunk, err error) {
	ui.Userf("error: failed at conflict %d/%d (%s)", index+1, total, chunk.Path)
	if index > 0 {
		ui.Userf("  hint: %d conflict(s) resolved before failure; no changes written", index)
	} else {
		ui.User("  hint: no changes written")
	}
	ui.Filef("chunk %d/%d resolution error (scope=%s): %v", index+1, total, chunk.Path, err)
	ui.Filef("chunk %d/%d conflict block:\n%s", index+1, total, chunk.TargetCode)
}

func reportSyntaxFailure(summary, issue string) {
	ui.Both(summary)
	if issue != "" {
		ui.Userf("  syntax issue: %s", issue)
		ui.Filef("syntax issue detail: %s", issue)
	}
}
