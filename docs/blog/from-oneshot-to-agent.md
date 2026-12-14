# From one-shot LLM to an agentic merge loop

*How I upgraded async-merge — and why an agent loop is a natural fit for a fail-closed Git merge driver.*

![Demo poster](./async-merge-agentic-demo-poster.png)

<video src="./async-merge-agentic-demo.mp4" controls width="100%"></video>

*~80s silent walkthrough (read-friendly pace): product problem → one-shot gap → why agents fit merge checks → loop repair → takeaway.*

![Why agentic fits](./why-agentic-fits.png)

---

## Where we started

[async-merge](https://github.com/mvaibhav77/async-merge) helps Git resolve conflicts. For each conflict chunk it used to:

1. Build a strong prompt  
2. Call the model **once** (`Resolve(prompt)`)  
3. Save the string  
4. After **all** chunks: stitch, then syntax + member checks  

That is a **prompt-calling** app. Fail-closed was right for a merge driver (never write bad code). The gap: when checks failed, the model never saw *why*, so it could not help fix the draft.

---

## Why an agentic loop fits *this* tool

Merge drivers are not chatbots. They already have **ground-truth checks**:

- tree-sitter syntax validation  
- AST / member guards (“did we drop a method from either side?”)

Those checks are exactly what an agent should **observe**. Turning them into tools (or post-answer verifiers) means:

| Without a loop | With a loop |
|----------------|-------------|
| Check fails after the fact → discard merge | Check fails → append error → model retries |
| One chance per chunk | Bounded chances (step cap) |
| Prompt hope (“keep both sides”) | Plan checklist your **code** enforces |

Also:

- Conflicts are **small, local** tasks — good for short plans (`keep retry`, `keep timeout`)  
- Product is already **fail-closed** — step cap maps cleanly to “give up, leave markers”  
- Multiple conflicts in one file benefit from **file memory** (short decision lines), not dumping full tool traces

So agentic mode is not “AI for AI’s sake.” It reuses the safety machinery we already trusted, *inside* the resolve step.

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

**Walkthrough:** model returns only `retry` → plan check fails (soft) → model sees “missing timeout” → returns both → accept → remember decision for the next chunk.

---

## How I learned it

Theory first, then code one piece at a time:

1. LLM call vs agent  
2. Loop + stop outcomes (success / fail closed)  
3. Working memory = message list  
4. Tools (model asks; code runs; append results)  
5. Plan = success criteria  
6. File memory across chunks  

Then wire behind a flag so default stays one-shot.

---

## Try it

```bash
# default — one-shot
./async-merge base.ts local.ts master.ts

# agentic loop
ASYNC_MERGE_AGENT=1 ./async-merge base.ts local.ts master.ts

# offline narration (scripted model, no API key)
go run ./scripts/demo-agentic-loop
```

Core package: `internal/core/ai/agent`.

---

## What I’d tell past me

- Agents are a **control structure**, not vibes  
- Soft failure ≠ fail closed  
- If a check isn’t in the messages, the agent didn’t observe it  
- Your existing validators are the best first tools  

---

*Built on async-merge. Demo video is silent so you can read every slide.*
