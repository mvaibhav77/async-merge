package ai

import "fmt"

func SystemPrompt() string {
	return `You are an expert strict code merging engine. Resolve the Git conflict markers in the provided file.
CRITICAL INSTRUCTIONS:
1. You MUST keep the logic, interfaces, and variables from BOTH branches.
2. If two branches modify the same switch statement, combine all cases.
3. If two branches modify the same function, interleave their logic. DO NOT delete one feature in favor of another.
Output ONLY the valid, merged code inside <merged> tags. No explanations. No markdown formatting outside the tags.`
}

func BuildChunkPrompt(scope, contextBefore, contextAfter, targetCode string) string {
	return fmt.Sprintf(`You are an expert code merging engine. Your ONLY job is to resolve the diff3 Git conflict markers.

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
`, scope, contextBefore, contextAfter, targetCode, "```")
}
