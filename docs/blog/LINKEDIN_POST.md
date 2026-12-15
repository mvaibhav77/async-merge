# LinkedIn post (draft)

Copy/paste and swap in your blog URL when published:

---

I upgraded a real Git merge driver from a one-shot LLM call to a bounded agentic loop. Then I wrote up why that pattern fits this kind of tool.

async-merge already had strong checks (syntax, AST/members) and fail-closed behavior. The old path called the model once per conflict and only validated after. If something failed, the model never saw why.

Agentic mode (`ASYNC_MERGE_AGENT=1`) turns those checks into observations inside a loop: plan, act, observe, continue. There’s a step cap. Same safety cage. Better repair.

The biggest lesson for me: agents aren’t longer prompts. They’re a loop you own. And merge tools already have the perfect tools for that loop.

Demo (about 80s, readable pace) and write-up:
[BLOG_URL]

#AI #Agents #SoftwareEngineering #Golang #Git #BuildInPublic

---

## Short variant

I turned a one-shot LLM merge helper into a bounded agent loop.

Why it fits: merge drivers already have ground-truth checks (syntax, members) and fail-closed rules. Those become observe + retry inside a step cap.

Lesson: agents are not longer prompts. They’re a loop your code runs.

Demo + blog: [BLOG_URL]
