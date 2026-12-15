# From one-shot LLM to an agentic merge loop

How I upgraded async-merge, and why an agent loop actually makes sense for a fail-closed Git merge driver.

![Demo poster](./async-merge-agentic-demo-poster.png)

<video src="./async-merge-agentic-demo.mp4" controls width="100%"></video>

About 80 seconds, silent, paced so you can read the slides. Walks through the product problem, what one-shot misses, why agents fit merge checks, a repair loop, and the takeaway.

![Why agentic fits](./why-agentic-fits.png)

---

## Where we started

[async-merge](https://github.com/mvaibhav77/async-merge) helps Git resolve conflicts. For each conflict chunk the flow used to look like this:

1. Build a strong prompt
2. Call the model **once** (`Resolve(prompt)`)
3. Save the string
4. After **all** chunks, stitch the file and run syntax plus member checks

That’s a prompt-calling app. Fail-closed was still the right call for a merge driver. You never want bad code written to disk. The annoying part was different. When those checks failed, the model never saw *why*, so it had no way to help fix the draft.

---

## Why an agentic loop fits *this* tool

Merge drivers are not chatbots. They already ship with ground-truth checks:

- tree-sitter syntax validation
- AST / member guards (“did we drop a method from either side?”)

Those checks are exactly what an agent should observe. Once you turn them into tools (or into verifiers that run after a candidate answer), the shape of the system changes:

| Without a loop | With a loop |
|----------------|-------------|
| Check fails after the fact, discard the merge | Check fails, append the error, model retries |
| One chance per chunk | Bounded chances (step cap) |
| Hope the prompt said “keep both sides” | A plan checklist your **code** enforces |

A few more reasons this product was a good fit:

- Conflicts are small and local, so short plans work (`keep retry`, `keep timeout`)
- The product is already fail-closed, so a step cap maps cleanly to “give up and leave markers”
- Multiple conflicts in one file benefit from file memory (short decision lines), without dumping full tool traces into the next prompt

Agentic mode is not “AI for AI’s sake.” It reuses the safety machinery we already trusted, but moves it *inside* the resolve step.

![One-shot vs agentic](./oneshot-vs-agentic.png)

---

## One-shot vs agentic

| | One-shot (default) | Agentic (`ASYNC_MERGE_AGENT=1`) |
|--|--------------------|----------------------------------|
| Calls per chunk | 1 | Up to max steps |
| State | None | Message list = working memory |
| Tools | No | e.g. `validate_syntax` |
| Plan | Hope in the prompt | Data your code verifies |
| Across chunks | Independent | Decision lines (file memory) |
| Stop | Single return | Success or fail closed (step cap) |

Quick walkthrough. The model returns only `retry`. The plan check fails (soft). The model sees “missing timeout.” It returns both. We accept the chunk and remember that decision for the next conflict.

---

## How I learned it

I did theory first, then code one piece at a time:

1. LLM call vs agent
2. Loop + stop outcomes (success / fail closed)
3. Working memory = message list
4. Tools (model asks, code runs, results get appended)
5. Plan = success criteria
6. File memory across chunks

Then I wired it behind a flag so the default stayed one-shot.

---

## Try it

```bash
# default, one-shot
./async-merge base.ts local.ts master.ts

# agentic loop
ASYNC_MERGE_AGENT=1 ./async-merge base.ts local.ts master.ts

# offline narration (scripted model, no API key)
go run ./scripts/demo-agentic-loop
```

Core package: `internal/core/ai/agent`.

---

## What I’d tell past me

- Agents are a control structure, not vibes
- Soft failure is not the same thing as fail closed
- If a check never lands in the messages, the agent did not observe it
- Your existing validators are usually the best first tools

---

Built on async-merge. The demo video is silent so you can actually read every slide.
