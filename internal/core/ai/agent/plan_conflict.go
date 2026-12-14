package agent

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	reIdent       = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	reLineComment = regexp.MustCompile(`(?m)//.*$`)
	reBlockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	reStringLit   = regexp.MustCompile(`'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"|` + "`" + `(?:\\.|[^` + "`" + `\\])*` + "`")
)

// PlanFromConflict builds a checkable plan from a diff3 conflict block by
// collecting identifiers that appear only on ours or only on theirs.
func PlanFromConflict(targetCode string) Plan {
	ours, theirs := splitConflictSides(targetCode)
	oursOnly, theirsOnly := exclusiveIdents(stripNoise(ours), stripNoise(theirs))
	return Plan{
		KeepOurs:   limitSymbols(oursOnly, 8),
		KeepTheirs: limitSymbols(theirsOnly, 8),
	}
}

func stripNoise(s string) string {
	s = reBlockComment.ReplaceAllString(s, " ")
	s = reLineComment.ReplaceAllString(s, " ")
	s = reStringLit.ReplaceAllString(s, " ")
	return s
}

func splitConflictSides(target string) (ours, theirs string) {
	lines := strings.Split(target, "\n")
	var oursB, theirsB strings.Builder
	section := "" // "", "ours", "base", "theirs"
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "<<<<<<<"):
			section = "ours"
			continue
		case strings.HasPrefix(line, "|||||||"):
			section = "base"
			continue
		case strings.HasPrefix(line, "======="):
			section = "theirs"
			continue
		case strings.HasPrefix(line, ">>>>>>>"):
			section = ""
			continue
		}
		switch section {
		case "ours":
			oursB.WriteString(line)
			oursB.WriteByte('\n')
		case "theirs":
			theirsB.WriteString(line)
			theirsB.WriteByte('\n')
		}
	}
	return oursB.String(), theirsB.String()
}

func exclusiveIdents(ours, theirs string) (oursOnly, theirsOnly []string) {
	oSet := identSet(ours)
	tSet := identSet(theirs)
	for id := range oSet {
		if !tSet[id] && !isNoiseIdent(id) {
			oursOnly = append(oursOnly, id)
		}
	}
	for id := range tSet {
		if !oSet[id] && !isNoiseIdent(id) {
			theirsOnly = append(theirsOnly, id)
		}
	}
	return oursOnly, theirsOnly
}

func identSet(s string) map[string]bool {
	out := make(map[string]bool)
	for _, m := range reIdent.FindAllString(s, -1) {
		out[m] = true
	}
	return out
}

func isNoiseIdent(id string) bool {
	switch strings.ToLower(id) {
	case "head", "master", "main", "ours", "theirs", "base",
		"const", "let", "var", "function", "class", "return", "if", "else",
		"for", "while", "true", "false", "null", "undefined", "this",
		"import", "export", "from", "async", "await", "new", "type", "interface":
		return true
	}
	if len(id) <= 1 {
		return true
	}
	// All caps short tokens (often conflict labels) — still allow longer ones.
	allUpper := true
	for _, r := range id {
		if unicode.IsLetter(r) && !unicode.IsUpper(r) {
			allUpper = false
			break
		}
	}
	if allUpper && len(id) <= 3 {
		return true
	}
	return false
}

func limitSymbols(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	return in[:n]
}
