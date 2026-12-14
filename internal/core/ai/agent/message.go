package agent

// Role is who produced one turn in the agent conversation.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// ToolCall is the model asking our code to run a named tool.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string // JSON object as a string
}

// Message is one turn. The []Message the loop holds is working memory.
type Message struct {
	Role       Role
	Content    string
	ToolCalls  []ToolCall // assistant turns that request tools
	ToolCallID string     // tool turns: which call this result answers
	Name       string     // tool turns: tool name
}

// StepResult is one model reply: either tool calls or a final answer.
type StepResult struct {
	Content   string
	ToolCalls []ToolCall
}

// Final reports whether this step is a finished answer (no tool calls).
func (s StepResult) Final() bool {
	return len(s.ToolCalls) == 0
}
