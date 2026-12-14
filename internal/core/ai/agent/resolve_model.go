package agent

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// ResolveFunc is a one-shot LLM call (system is already applied by the callee
// or embedded in the prompt). Used to adapt ai.ResolveWithLLM to Model.Step.
type ResolveFunc func(prompt string) (string, error)

// ResolveModel turns a one-shot resolver into an agent Model by flattening
// working memory into a prompt and parsing either a tool call or final code.
// Native provider tool APIs can replace this later without changing Loop.
type ResolveModel struct {
	Resolve ResolveFunc
}

var (
	reToolCallTag = regexp.MustCompile(`(?s)<tool_call>\s*(\{.*?\})\s*</tool_call>`)
	reMergedTag   = regexp.MustCompile(`(?s)<merged>(.*?)(</merged>|$)`)
)

func (m *ResolveModel) Step(messages []Message, tools []Tool) (StepResult, error) {
	if m == nil || m.Resolve == nil {
		return StepResult{}, fmt.Errorf("agent: ResolveModel.Resolve is required")
	}
	prompt := formatStepPrompt(messages, tools)
	raw, err := m.Resolve(prompt)
	if err != nil {
		return StepResult{}, err
	}
	return parseModelOutput(raw), nil
}

func formatStepPrompt(messages []Message, tools []Tool) string {
	var b strings.Builder
	b.WriteString("You are resolving a git conflict inside an agent loop.\n")
	b.WriteString("Either call a tool OR return the final replacement code.\n\n")

	if len(tools) > 0 {
		b.WriteString("Available tools:\n")
		for _, t := range tools {
			fmt.Fprintf(&b, "- %s: %s\n", t.Name, t.Description)
		}
		b.WriteString("\nTo call a tool, output ONLY:\n")
		b.WriteString("<tool_call>{\"name\":\"TOOL_NAME\",\"arguments\":{...}}</tool_call>\n")
		b.WriteString("arguments for validate_syntax must be {\"code\":\"...\"}.\n\n")
	}

	b.WriteString("To finish, output ONLY the replacement code inside <merged>...</merged>.\n")
	b.WriteString("No markdown fences. No explanation outside the tags.\n\n")
	b.WriteString("Conversation so far:\n")
	for _, msg := range messages {
		switch msg.Role {
		case RoleSystem:
			fmt.Fprintf(&b, "[system]\n%s\n\n", msg.Content)
		case RoleUser:
			fmt.Fprintf(&b, "[user]\n%s\n\n", msg.Content)
		case RoleAssistant:
			if len(msg.ToolCalls) > 0 {
				for _, c := range msg.ToolCalls {
					fmt.Fprintf(&b, "[assistant tool_call]\n%s %s\n\n", c.Name, c.Arguments)
				}
			} else {
				fmt.Fprintf(&b, "[assistant]\n%s\n\n", msg.Content)
			}
		case RoleTool:
			fmt.Fprintf(&b, "[tool %s]\n%s\n\n", msg.Name, msg.Content)
		}
	}
	b.WriteString("Your next action:")
	return b.String()
}

type toolCallJSON struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

func parseModelOutput(raw string) StepResult {
	raw = strings.TrimSpace(raw)
	if m := reToolCallTag.FindStringSubmatch(raw); len(m) > 1 {
		var tc toolCallJSON
		if err := json.Unmarshal([]byte(m[1]), &tc); err == nil && tc.Name != "" {
			args := strings.TrimSpace(string(tc.Arguments))
			if args == "" {
				args = "{}"
			}
			// Allow arguments as a JSON string value.
			if len(args) > 0 && args[0] == '"' {
				var s string
				if json.Unmarshal([]byte(args), &s) == nil {
					args = s
				}
			}
			return StepResult{
				Content: "tool call",
				ToolCalls: []ToolCall{{
					ID:        "call-1",
					Name:      tc.Name,
					Arguments: args,
				}},
			}
		}
	}

	code := raw
	if m := reMergedTag.FindStringSubmatch(raw); len(m) > 1 {
		code = strings.TrimRight(m[1], " \t\r\n")
		// Drop leading blank lines; keep indent of first code line.
		lines := strings.Split(code, "\n")
		for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
			lines = lines[1:]
		}
		code = strings.Join(lines, "\n")
	}
	return StepResult{Content: code}
}
