# From one-shot LLM to an agentic merge loop

*How I upgraded async-merge — and what I learned by building the loop myself.*

![Demo poster](./async-merge-agentic-demo-poster.png)

<video src="./async-merge-agentic-demo.mp4" controls width="100%"></video>

*(~22s silent walkthrough: conflict → one-shot gap → agent loop with plan check → success)*

---

## Where we started

[async-merge](https://github.com/mvaibhav77/async-merge) is a Git merge helper. For each conflict it used to do this:

1. Build a strong prompt  
2. Call the model **once** (`Resolve(prompt)`)  
3. Save the string  
4. After **all** chunks: stitch the file and run syntax + member checks  

That is a **prompt-calling app**. Fail-closed was correct for a merge driver. The gap: the model never saw *why* a check failed, so it could not participate in the fix.

---

## What “agentic” meant here

Not a longer system prompt. A **bounded loop our code owns**:

```text
messages (working memory)
  → model step
  → tool? run it, append result, continue
  → final code? check plan → miss = soft continue
  → success or step-cap fail closed
```

Then short **file memory** (decision lines) for the next conflict chunk.

| | One-shot | Agentic (`ASYNC_MERGE_AGENT=1`) |
|--|----------|----------------------------------|
| Calls per chunk | 1 | Up to max steps |
| State | None | Message list |
| Tools | No | e.g. `validate_syntax` |
| Plan | Hope in the prompt | Checklist **our code** verifies |
| Across chunks | Independent | Decision lines |
| Stop | Single return | Success or fail closed |

---

## How I learned it

Theory first, then one piece of code at a time:

1. LLM call vs agent  
2. Loop + stop outcomes (success / fail closed; step cap ⊂ fail closed)  
3. Working memory = message list  
4. Tools (model asks; code runs; append results)  
5. Plan = success criteria  
6. File memory vs retrieval  

Then implement B1→B4 in Go, then wire behind a flag so default stays one-shot.

---

## Try it

```bash
# default — one-shot (unchanged)
./async-merge base.ts local.ts master.ts

# agentic loop
ASYNC_MERGE_AGENT=1 ./async-merge base.ts local.ts master.ts

# offline narration of the loop
go run ./scripts/demo-agentic-loop
```

Core package: `internal/core/ai/agent`.

---

## What I’d tell past me

- Agents are a **control structure**, not vibes.  
- Soft failure (bad draft) ≠ fail closed (out of steps / can’t continue).  
- If a check isn’t in the message list, the agent didn’t observe it.  
- Frameworks rename these ideas; learn the loop before the library.

---

*Built on async-merge. Demo video is silent by design — read the slides as the story.*
