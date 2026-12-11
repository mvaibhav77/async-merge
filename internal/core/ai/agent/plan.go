package agent

import (
	"fmt"
	"strings"
)

// Plan lists symbols that must survive the merge. It defines success criteria
// for this chunk (topic 5) — not a new stop type.
type Plan struct {
	KeepOurs   []string
	KeepTheirs []string
}

// AllSymbols returns KeepOurs then KeepTheirs (deduplicated).
func (p Plan) AllSymbols() []string {
	seen := make(map[string]bool)
	var out []string
	for _, s := range append(append([]string{}, p.KeepOurs...), p.KeepTheirs...) {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// Missing returns plan symbols that do not appear as substrings in code.
func (p Plan) Missing(code string) []string {
	var missing []string
	for _, s := range p.AllSymbols() {
		if !strings.Contains(code, s) {
			missing = append(missing, s)
		}
	}
	return missing
}

// Summary is a short line for working memory and (later) file memory.
func (p Plan) Summary() string {
	ours := strings.Join(p.KeepOurs, ", ")
	theirs := strings.Join(p.KeepTheirs, ", ")
	switch {
	case ours != "" && theirs != "":
		return fmt.Sprintf("kept %s from ours, %s from theirs", ours, theirs)
	case ours != "":
		return fmt.Sprintf("kept %s from ours", ours)
	case theirs != "":
		return fmt.Sprintf("kept %s from theirs", theirs)
	default:
		return "no symbols planned"
	}
}

// PlanMessage embeds the plan in working memory so later steps can see it.
func PlanMessage(plan Plan) Message {
	return Message{
		Role: RoleUser,
		Content: fmt.Sprintf(
			"Merge plan:\n- keep from ours: %s\n- keep from theirs: %s\nFollow this plan. Every listed symbol must appear in the final code.",
			strings.Join(plan.KeepOurs, ", "),
			strings.Join(plan.KeepTheirs, ", "),
		),
	}
}
