# LinkedIn post (draft)

Copy/paste and swap in your blog URL when published:

---

I upgraded a real merge tool from a **one-shot LLM call** to a small **agentic loop** — and wrote up what I learned.

async-merge used to: build a prompt → call the model once → validate the file later.  
Strong prompts. Fail-closed for Git. But the model never saw *why* a merge failed.

Now (opt-in): plan → act → observe → continue inside a step cap.  
Working memory is the message list. Tools run in our code. Success criteria are checked by us — not “the model pinky-promise.”

Biggest lesson: **agents aren’t longer prompts. They’re a loop you own.**

I learned theory first (loop, memory, tools, plan), then implemented it in Go step by step, then wired it behind `ASYNC_MERGE_AGENT=1` so the default stays one-shot.

Short demo + write-up:  
👉 [BLOG_URL]

#AI #Agents #SoftwareEngineering #Golang #Git #BuildInPublic

---

## Short variant (~half length)

I turned a one-shot LLM merge helper into a bounded agent loop.

Same product goal (git merge → done). Different control structure: plan, tools, message memory, step-cap fail closed.

Lesson: agents ≠ longer prompts. They’re a loop your code runs.

Demo + blog: [BLOG_URL]
