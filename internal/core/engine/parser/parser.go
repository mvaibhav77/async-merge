package parser

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultCoalesceLines      = 0
	defaultMaxContextLines    = 8
	defaultMaxExpansionFactor = 3
)

type ConflictChunk struct {
	MarkerStart   int
	MarkerEnd     int
	StartLine     int // alias for MarkerStart
	EndLine       int // alias for MarkerEnd
	Path          string
	TargetCode    string
	ContextBefore string
	ContextAfter  string
}

func getCoalesceLines() int {
	if v := os.Getenv("ASYNC_MERGE_COALESCE_LINES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n
		}
	}
	return defaultCoalesceLines
}

func getMaxContextLines() int {
	if v := os.Getenv("ASYNC_MERGE_CONTEXT_LINES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return defaultMaxContextLines
}

func getMaxExpansionFactor() int {
	if v := os.Getenv("ASYNC_MERGE_MAX_EXPANSION"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return defaultMaxExpansionFactor
}

func blockPriority(nodeType string) int {
	switch nodeType {
	case "method_declaration", "method_definition", "function_declaration", "function_definition", "function_item":
		return 3
	case "class_declaration", "class_definition", "struct_declaration", "struct_item", "interface_declaration":
		return 1
	default:
		return 0
	}
}

func nameInContext(name, text string) bool {
	if name == "" || name == "anonymous" {
		return false
	}
	return strings.Contains(text, name)
}

func distanceToNameAbove(lines []string, markerStart int, name string) int {
	for i := markerStart - 1; i >= 0; i-- {
		if isConflictMarkerLine(lines[i]) {
			continue
		}
		if strings.Contains(lines[i], name) {
			return markerStart - i
		}
	}
	return 9999
}

func distanceToNameNearConflict(lines []string, markerStart, markerEnd int, name string) int {
	for i := markerStart; i <= markerEnd; i++ {
		if isConflictMarkerLine(lines[i]) {
			continue
		}
		if strings.Contains(lines[i], name) {
			return 0
		}
	}
	return distanceToNameAbove(lines, markerStart, name)
}

func resolveScopeForConflict(lines []string, markerStart, markerEnd int, blocks []CodeBlock, maxContext int) string {
	start := markerStart - maxContext
	if start < 0 {
		start = 0
	}
	end := markerEnd + maxContext
	if end >= len(lines) {
		end = len(lines) - 1
	}

	var parts []string
	for i := start; i <= end; i++ {
		if isConflictMarkerLine(lines[i]) {
			continue
		}
		parts = append(parts, lines[i])
	}
	contextText := strings.Join(parts, "\n")

	bestDistance := 9999
	bestPriority := -1
	bestPath := "Global Scope"

	for _, b := range blocks {
		if !nameInContext(b.Name, contextText) {
			continue
		}
		dist := distanceToNameNearConflict(lines, markerStart, markerEnd, b.Name)
		priority := blockPriority(b.Type)
		if dist < bestDistance || (dist == bestDistance && priority > bestPriority) {
			bestDistance = dist
			bestPriority = priority
			bestPath = fmt.Sprintf("%s %s", b.Type, b.Name)
		}
	}

	return bestPath
}

func resolveScope(contextText string, blocks []CodeBlock) string {
	bestPriority := -1
	bestSpan := int(^uint(0) >> 1)
	bestPath := "Global Scope"

	for _, b := range blocks {
		if !nameInContext(b.Name, contextText) {
			continue
		}
		priority := blockPriority(b.Type)
		span := b.EndLine - b.StartLine
		if priority > bestPriority || (priority == bestPriority && span < bestSpan) {
			bestPriority = priority
			bestSpan = span
			bestPath = fmt.Sprintf("%s %s", b.Type, b.Name)
		}
	}

	return bestPath
}

func shouldCoalesce(scopeA, scopeB string, gapLines, maxGap int) bool {
	if scopeA != scopeB {
		return false
	}
	if scopeA == "Global Scope" {
		return false
	}
	return gapLines <= maxGap
}

func hasNonConflictContentBetween(lines []string, endLine, startLine int) bool {
	for i := endLine + 1; i < startLine; i++ {
		if isConflictMarkerLine(lines[i]) {
			continue
		}
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			continue
		}
		if isStructuralCloserLine(lines[i]) {
			continue
		}
		return true
	}
	return false
}

func isConflictMarkerLine(line string) bool {
	return strings.HasPrefix(line, "<<<<<<<") ||
		strings.HasPrefix(line, "=======") ||
		strings.HasPrefix(line, "|||||||") ||
		strings.HasPrefix(line, ">>>>>>>")
}

type rawConflict struct {
	markerStart int
	markerEnd   int
}

func findRawConflicts(lines []string) []rawConflict {
	var conflicts []rawConflict
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "<<<<<<<") {
			continue
		}
		start := i
		end := i
		for j := end + 1; j < len(lines); j++ {
			if strings.HasPrefix(lines[j], ">>>>>>>") {
				end = j
				break
			}
		}
		conflicts = append(conflicts, rawConflict{markerStart: start, markerEnd: end})
		i = end
	}
	return conflicts
}

func extractContextBefore(lines []string, markerStart, lastConflictEnd, maxLines int) string {
	if markerStart <= 0 {
		return ""
	}

	cbStart := markerStart - 1
	linesWalked := 0
	for cbStart > lastConflictEnd && linesWalked < maxLines {
		if cbStart <= lastConflictEnd {
			break
		}
		cbStart--
		linesWalked++
	}

	if cbStart < 0 {
		cbStart = 0
	}
	if cbStart <= lastConflictEnd {
		cbStart = lastConflictEnd + 1
	}
	if cbStart >= markerStart {
		return ""
	}

	return strings.Join(lines[cbStart:markerStart], "\n")
}

func extractContextAfter(lines []string, markerEnd, maxLines int) string {
	if markerEnd+1 >= len(lines) {
		return ""
	}

	caEnd := markerEnd
	linesWalked := 0
	for caEnd+1 < len(lines) && linesWalked < maxLines {
		next := caEnd + 1
		if strings.HasPrefix(lines[next], "<<<<<<<") {
			break
		}
		caEnd = next
		linesWalked++
	}

	if caEnd <= markerEnd {
		return ""
	}

	return strings.Join(lines[markerEnd+1:caEnd+1], "\n")
}

func coalesceConflicts(lines []string, candidates []ConflictChunk, maxGap int) []ConflictChunk {
	if candidates == nil {
		return nil
	}

	var merged []ConflictChunk
	i := 0
	for i < len(candidates) {
		current := candidates[i]
		j := i + 1
		for j < len(candidates) {
			gap := candidates[j].MarkerStart - current.MarkerEnd - 1
			if !shouldCoalesce(current.Path, candidates[j].Path, gap, maxGap) {
				break
			}
			if hasNonConflictContentBetween(lines, current.MarkerEnd, candidates[j].MarkerStart) {
				break
			}
			current.MarkerEnd = candidates[j].MarkerEnd
			current.EndLine = current.MarkerEnd
			current.ContextAfter = candidates[j].ContextAfter
			j++
		}
		current.TargetCode = strings.Join(lines[current.MarkerStart:current.MarkerEnd+1], "\n")
		merged = append(merged, current)
		i = j
	}
	return merged
}

func ExtractChunks(content string, blocks []CodeBlock) []ConflictChunk {
	lines := strings.Split(content, "\n")
	raw := findRawConflicts(lines)
	if len(raw) == 0 {
		return nil
	}

	maxContext := getMaxContextLines()
	coalesceLines := getCoalesceLines()
	lastConflictEnd := -1

	var candidates []ConflictChunk
	for _, rc := range raw {
		ctxBefore := extractContextBefore(lines, rc.markerStart, lastConflictEnd, maxContext)
		ctxAfter := extractContextAfter(lines, rc.markerEnd, maxContext)
		targetCode := strings.Join(lines[rc.markerStart:rc.markerEnd+1], "\n")
		path := resolveScopeForConflict(lines, rc.markerStart, rc.markerEnd, blocks, maxContext)

		candidates = append(candidates, ConflictChunk{
			MarkerStart:   rc.markerStart,
			MarkerEnd:     rc.markerEnd,
			StartLine:     rc.markerStart,
			EndLine:       rc.markerEnd,
			Path:          path,
			TargetCode:    targetCode,
			ContextBefore: ctxBefore,
			ContextAfter:  ctxAfter,
		})

		lastConflictEnd = rc.markerEnd
	}

	return coalesceConflicts(lines, candidates, coalesceLines)
}

func linesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if strings.TrimSpace(a[i]) != strings.TrimSpace(b[i]) {
			return false
		}
	}
	return true
}

func stripEchoedContext(lines []string, ctxBefore, ctxAfter string) []string {
	beforeLines := strings.Split(ctxBefore, "\n")
	for n := min(len(beforeLines), len(lines)); n > 0; n-- {
		suffix := beforeLines[len(beforeLines)-n:]
		if linesEqual(lines[:n], suffix) {
			lines = lines[n:]
			break
		}
	}

	afterLines := strings.Split(ctxAfter, "\n")
	for n := min(len(afterLines), len(lines)); n > 0; n-- {
		prefix := afterLines[:n]
		if linesEqual(lines[len(lines)-n:], prefix) {
			lines = lines[:len(lines)-n]
			break
		}
	}

	return lines
}

func stripConflictMarkers(lines []string) []string {
	var cleaned []string
	for _, line := range lines {
		if isConflictMarkerLine(line) {
			continue
		}
		cleaned = append(cleaned, line)
	}
	return cleaned
}

func capExpansion(lines []string, chunk ConflictChunk, maxFactor int) []string {
	targetLines := strings.Split(chunk.TargetCode, "\n")
	maxLines := len(targetLines) * maxFactor
	if maxLines < 5 {
		maxLines = 5
	}
	if len(lines) <= maxLines {
		return lines
	}

	afterLines := strings.Split(chunk.ContextAfter, "\n")
	for i := 0; i < len(lines); i++ {
		for n := 1; n <= min(len(afterLines), len(lines)-i); n++ {
			if linesEqual(lines[i:i+n], afterLines[:n]) {
				return lines[:i]
			}
		}
	}

	return lines[:maxLines]
}

// braceDeltaOutsideStrings counts { / } outside quotes and template literals.
// Template `${...}` braces must not look like structural opens/closes.
func braceDeltaOutsideStrings(line string) int {
	depth := 0
	inSingle, inDouble, inTemplate := false, false, false
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if (inSingle || inDouble || inTemplate) && ch == '\\' {
			escaped = true
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inTemplate {
			if ch == '`' {
				inTemplate = false
				continue
			}
			// Skip ${ ... } interpolation (naive balanced scan).
			if ch == '$' && i+1 < len(line) && line[i+1] == '{' {
				i += 2
				nested := 1
				for i < len(line) && nested > 0 {
					switch line[i] {
					case '{':
						nested++
					case '}':
						nested--
					case '\\':
						i++
					case '\'', '"', '`':
						// ignore string starts inside ${} for this rough scan
					}
					if nested > 0 {
						i++
					}
				}
				continue
			}
			continue
		}
		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '`':
			inTemplate = true
		case '{':
			depth++
		case '}':
			depth--
		}
	}
	return depth
}

func braceDepth(lines []string) int {
	depth := 0
	for _, line := range lines {
		depth += braceDeltaOutsideStrings(line)
	}
	return depth
}

func resolvedOpensBrace(lines []string) bool {
	for _, line := range lines {
		if strings.Contains(stripJSStrings(line), "{") {
			return true
		}
	}
	return false
}

// stripJSStrings removes '…', "…", and `…` (with ${} skipped) for structural scans.
func stripJSStrings(line string) string {
	var b strings.Builder
	inSingle, inDouble, inTemplate := false, false, false
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if (inSingle || inDouble || inTemplate) && ch == '\\' {
			escaped = true
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		if inDouble {
			if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inTemplate {
			if ch == '`' {
				inTemplate = false
				continue
			}
			if ch == '$' && i+1 < len(line) && line[i+1] == '{' {
				i += 2
				nested := 1
				for i < len(line) && nested > 0 {
					switch line[i] {
					case '{':
						nested++
					case '}':
						nested--
					case '\\':
						i++
					}
					if nested > 0 {
						i++
					}
				}
				continue
			}
			continue
		}
		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '`':
			inTemplate = true
		default:
			b.WriteByte(ch)
		}
	}
	return b.String()
}

func isStructuralCloserLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	return trimmed == "}" || trimmed == "};"
}

func skipLeadingStructuralClosers(lines []string) []string {
	i := 0
	for i < len(lines) {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" {
			i++
			continue
		}
		if isConflictMarkerLine(lines[i]) {
			break
		}
		if isStructuralCloserLine(lines[i]) {
			i++
			continue
		}
		break
	}
	return lines[i:]
}

func collectLeadingStructuralClosers(after []string) (closers []string, rest []string) {
	i := 0
	for i < len(after) {
		trimmed := strings.TrimSpace(after[i])
		if trimmed == "" {
			i++
			continue
		}
		if isConflictMarkerLine(after[i]) {
			break
		}
		if isStructuralCloserLine(after[i]) {
			closers = append(closers, after[i])
			i++
			continue
		}
		break
	}
	return closers, after[i:]
}

// trimOrphanTailClosers removes diff3 orphan closing braces from after when resolved
// output is already brace-balanced (whole-function/declaration replacement).
func trimOrphanTailClosers(resolvedLines, after []string) []string {
	depth := braceDepth(resolvedLines)
	hasOpen := resolvedOpensBrace(resolvedLines)

	closers, rest := collectLeadingStructuralClosers(after)

	if depth == 0 && hasOpen {
		return rest
	}

	if depth > 0 && len(closers) > 0 {
		need := depth
		if len(closers) > need {
			closers = closers[len(closers)-need:]
		}
		for _, c := range closers {
			depth += braceDepth([]string{c})
		}
		if depth == 0 && hasOpen {
			rest = skipLeadingStructuralClosers(rest)
		}
		return append(closers, rest...)
	}

	return after
}

func sanitizeResolvedCode(resolved string, chunk ConflictChunk) []string {
	lines := strings.Split(resolved, "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []string{}
	}

	lines = stripConflictMarkers(lines)
	lines = stripEchoedContext(lines, chunk.ContextBefore, chunk.ContextAfter)
	lines = capExpansion(lines, chunk, getMaxExpansionFactor())

	return lines
}

var ErrLeftoverConflictMarkers = errors.New("leftover conflict markers after apply")

func ApplyResolutions(content string, chunks []ConflictChunk, resolvedStrings []string) (string, error) {
	lines := strings.Split(content, "\n")

	for i := len(chunks) - 1; i >= 0; i-- {
		chunk := chunks[i]
		resolvedLines := sanitizeResolvedCode(resolvedStrings[i], chunk)

		before := lines[:chunk.MarkerStart]
		var after []string
		if chunk.MarkerEnd+1 < len(lines) {
			after = lines[chunk.MarkerEnd+1:]
		}

		after = trimOrphanTailClosers(resolvedLines, after)

		for len(resolvedLines) > 0 && len(before) > 0 {
			firstLLM := strings.TrimSpace(resolvedLines[0])
			lastBefore := strings.TrimSpace(before[len(before)-1])
			if firstLLM == "" {
				resolvedLines = resolvedLines[1:]
				continue
			}
			if lastBefore == "" {
				break
			}
			if firstLLM == lastBefore {
				resolvedLines = resolvedLines[1:]
			} else {
				break
			}
		}

		for len(resolvedLines) > 0 && len(after) > 0 {
			lastLLM := strings.TrimSpace(resolvedLines[len(resolvedLines)-1])
			firstAfter := strings.TrimSpace(after[0])
			if lastLLM == "" {
				resolvedLines = resolvedLines[:len(resolvedLines)-1]
				continue
			}
			if firstAfter == "" {
				break
			}
			if lastLLM == firstAfter {
				resolvedLines = resolvedLines[:len(resolvedLines)-1]
			} else {
				break
			}
		}

		var newLines []string
		newLines = append(newLines, before...)
		newLines = append(newLines, resolvedLines...)
		newLines = append(newLines, after...)
		lines = newLines
	}

	result := strings.Join(lines, "\n")
	if len(content) > 0 && content[len(content)-1] == '\n' {
		result += "\n"
	}

	if strings.Contains(result, "<<<<<<<") {
		return result, ErrLeftoverConflictMarkers
	}

	return result, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
