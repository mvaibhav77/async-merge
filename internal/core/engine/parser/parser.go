package parser

import (
	"fmt"
	"strings"
)

// ConflictChunk represents the code to be sent to the LLM.
type ConflictChunk struct {
	StartLine     int    // The exact starting line of the slice
	EndLine       int    // The exact ending line of the slice
	Path          string // The semantic location (e.g., "method methodA")
	TargetCode    string // The code containing the conflict markers
	ContextBefore string // Up to 15 lines above
	ContextAfter  string // Up to 15 lines below
}

const contextLines = 15

// ExtractChunks scans the broken file and uses Clean AST blocks to find the perfect boundaries.
// If blocks is nil/empty, it degrades gracefully to a textual "Dumb Chunker".
func ExtractChunks(content string, blocks []CodeBlock) []ConflictChunk {
	lines := strings.Split(content, "\n")
	var chunks []ConflictChunk

	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "<<<<<<<") {
			// 1. Find where this specific Git conflict ends
			endIdx := i
			for j := i + 1; j < len(lines); j++ {
				if strings.HasPrefix(lines[j], ">>>>>>>") {
					endIdx = j
					break
				}
			}

			// 2. Fuzzy match the Scope (AST Brain). 
			// Because Git markers shift line numbers down, we use a generous +/- 30 line buffer.
			path := "Global/Unstructured Scope"
			for _, b := range blocks {
				if i >= b.StartLine-30 && i <= b.EndLine+30 {
					path = fmt.Sprintf("%s %s", b.Type, b.Name)
				}
			}

			// 3. STRICT TEXT EXTRACTION (The Dumb Chunker)
			// We only ever replace the exact lines containing the Git markers.
			chunkStart := i
			chunkEnd := endIdx

			// 4. Extract Context Before
			cbStart := chunkStart - contextLines
			if cbStart < 0 {
				cbStart = 0
			}
			ctxBefore := strings.Join(lines[cbStart:chunkStart], "\n")

			// 5. Extract Context After
			caEnd := chunkEnd + contextLines
			if caEnd >= len(lines) {
				caEnd = len(lines) - 1
			}
			ctxAfter := strings.Join(lines[chunkEnd+1 : caEnd+1], "\n")

			// 6. Extract the Writable Target (Just the markers and the conflict)
			targetCode := strings.Join(lines[chunkStart:chunkEnd+1], "\n")

			chunks = append(chunks, ConflictChunk{
				StartLine:     chunkStart,
				EndLine:       chunkEnd,
				Path:          path,
				TargetCode:    targetCode,
				ContextBefore: ctxBefore,
				ContextAfter:  ctxAfter,
			})

			i = chunkEnd
		}
	}

	return chunks
}

// ApplyResolutions splices the LLM's returned strings strictly over the extracted chunk boundaries.
func ApplyResolutions(content string, chunks []ConflictChunk, resolvedStrings []string) string {
	lines := strings.Split(content, "\n")

	// ALWAYS iterate backwards!
	// If we replace lines 10-20 with 5 lines of code, everything below shifts up.
	// Working bottom-up ensures our StartLine/EndLine indices remain perfectly accurate.
	for i := len(chunks) - 1; i >= 0; i-- {
		chunk := chunks[i]
		resolvedCode := resolvedStrings[i]

		resolvedLines := strings.Split(strings.TrimSpace(resolvedCode), "\n")

		before := lines[:chunk.StartLine]
		var after []string
		if chunk.EndLine+1 < len(lines) {
			after = lines[chunk.EndLine+1:]
		}

		var newLines []string
		newLines = append(newLines, before...)
		newLines = append(newLines, resolvedLines...)
		newLines = append(newLines, after...)
		lines = newLines
	}

	return strings.Join(lines, "\n")
}