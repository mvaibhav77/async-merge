// Offline terminal demo: one-shot vs agentic loop (no network).
// Run: go run ./scripts/demo-agentic-loop
package main

import (
	"fmt"
	"strings"
	"time"

	"async-merge/internal/core/ai/agent"
)

func main() {
	clear()
	title("async-merge: from one-shot LLM to an agentic loop")
	pause(900)

	section("1) The conflict")
	fmt.Println(`<<<<<<< ours
function retry() { return 1; }
=======
function timeout() { return 2; }
>>>>>>> theirs`)
	pause(1200)

	section("2) ONE-SHOT path (default)")
	fmt.Println("  BuildChunkPrompt → Resolve(prompt) once → save string")
	fmt.Println("  Model returns: function retry() { return 1; }")
	fmt.Println("  …later, full-file checks may fail. Model never saw why.")
	pause(1600)

	section("3) AGENTIC path (ASYNC_MERGE_AGENT=1)")
	fmt.Println("  messages = working memory")
	fmt.Println("  plan = keep retry (ours), timeout (theirs)")
	fmt.Println("  loop: act → observe → continue (until success or step cap)")
	pause(1400)

	conflict := `<<<<<<< ours
function retry() { return 1; }
=======
function timeout() { return 2; }
>>>>>>> theirs
`
	plan := agent.PlanFromConflict(conflict)
	mem := &agent.FileMemory{}

	fmt.Printf("\n  Plan: %s\n", plan.Summary())
	pause(800)

	model := agent.NewScriptedModel(
		agent.StepResult{Content: "function retry() { return 1; }"},
		agent.StepResult{Content: "function retry() { return timeout(1); }\n"},
	)
	model.OnStep = func(stepIndex int, messages []agent.Message) {
		fmt.Printf("\n  ── model step %d ──\n", stepIndex+1)
		for _, m := range messages {
			if m.Role == agent.RoleUser && strings.Contains(m.Content, "Plan check failed") {
				fmt.Println("  [observe] plan check failed → missing timeout (soft continue)")
			}
			if m.Role == agent.RoleTool {
				fmt.Printf("  [observe] tool %s → %s\n", m.Name, trim(m.Content, 60))
			}
		}
	}

	section("4) Running the loop")
	code, err := agent.ResolveChunk(agent.ChunkInput{
		Prompt:     "Resolve the conflict. Keep both sides.",
		TargetCode: conflict,
		Filename:   "demo.ts",
		Memory:     mem,
		Model:      model,
		MaxSteps:   4,
	})
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}
	pause(600)
	fmt.Println("\n  SUCCESS — accepted code:")
	fmt.Println(indent(code, "    "))
	fmt.Printf("\n  FileMemory: %v\n", mem.Decisions)
	pause(1200)

	section("5) What changed")
	fmt.Println("  One-shot:  ask once, hope, validate later")
	fmt.Println("  Agentic:  plan + tools + memory inside a bounded loop")
	fmt.Println("  Flag:     ASYNC_MERGE_AGENT=1")
	fmt.Println()
	fmt.Println("Done.")
}

func clear() { fmt.Print("\033[2J\033[H") }

func title(s string) {
	fmt.Println(strings.Repeat("═", 56))
	fmt.Println(s)
	fmt.Println(strings.Repeat("═", 56))
	fmt.Println()
}

func section(s string) {
	fmt.Println()
	fmt.Println("▸", s)
	fmt.Println(strings.Repeat("─", 40))
}

func pause(ms int) { time.Sleep(time.Duration(ms) * time.Millisecond) }

func indent(s, prefix string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return strings.Join(lines, "\n")
}

func trim(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
