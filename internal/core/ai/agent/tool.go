package agent

import "fmt"

// Tool is a named function the model may request. Phase B2 will add real
// merge tools; here we only need the shape so the loop can run tools.
type Tool struct {
	Name        string
	Description string
	Run         func(arguments string) (string, error)
}

// LookupTool finds a tool by name.
func LookupTool(tools []Tool, name string) (Tool, bool) {
	for _, t := range tools {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// RunToolCall executes one tool call and returns a RoleTool message.
func RunToolCall(tools []Tool, call ToolCall) Message {
	t, ok := LookupTool(tools, call.Name)
	if !ok {
		return Message{
			Role:       RoleTool,
			Name:       call.Name,
			ToolCallID: call.ID,
			Content:    fmt.Sprintf("error: unknown tool %q", call.Name),
		}
	}
	out, err := t.Run(call.Arguments)
	if err != nil {
		return Message{
			Role:       RoleTool,
			Name:       call.Name,
			ToolCallID: call.ID,
			Content:    fmt.Sprintf("error: %v", err),
		}
	}
	return Message{
		Role:       RoleTool,
		Name:       call.Name,
		ToolCallID: call.ID,
		Content:    out,
	}
}
