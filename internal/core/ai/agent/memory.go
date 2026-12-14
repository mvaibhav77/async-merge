package agent

import (
	"fmt"
	"strings"
)

// FileMemory stores short decisions across conflict chunks. Working memory
// (the Message slice) dies when a chunk finishes; this list survives.
type FileMemory struct {
	Decisions []string
}

// Remember appends one decision line (e.g. Plan.Summary()).
func (m *FileMemory) Remember(decision string) {
	decision = strings.TrimSpace(decision)
	if decision == "" {
		return
	}
	m.Decisions = append(m.Decisions, decision)
}

// PromptPrefix returns text to prepend to the next chunk's first user message.
// Empty when no prior decisions exist.
func (m *FileMemory) PromptPrefix() string {
	if m == nil || len(m.Decisions) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Prior merge decisions in this file:\n")
	for i, d := range m.Decisions {
		fmt.Fprintf(&b, "%d. %s\n", i+1, d)
	}
	b.WriteString("Stay consistent with these choices where they apply.")
	return b.String()
}

// WithFileMemory prepends prior decisions to the first user message, or
// inserts a new user message before the rest when there is no user turn yet.
func WithFileMemory(messages []Message, mem *FileMemory) []Message {
	prefix := mem.PromptPrefix()
	if prefix == "" {
		return append([]Message(nil), messages...)
	}
	out := append([]Message(nil), messages...)
	for i := range out {
		if out[i].Role == RoleUser {
			out[i].Content = prefix + "\n\n" + out[i].Content
			return out
		}
	}
	// No user message yet: insert after any leading system messages.
	insert := 0
	for insert < len(out) && out[insert].Role == RoleSystem {
		insert++
	}
	user := Message{Role: RoleUser, Content: prefix}
	out = append(out, Message{})
	copy(out[insert+1:], out[insert:])
	out[insert] = user
	return out
}
