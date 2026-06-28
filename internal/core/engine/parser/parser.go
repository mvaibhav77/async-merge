package parser

import (
	"fmt"
	"strings"
)

type ConflictChunk struct {
	StartLine     int
	EndLine       int
	Path          string
	TargetCode    string
	ContextBefore string
	ContextAfter  string
}

func ExtractChunks(content string, blocks []CodeBlock) []ConflictChunk {
	lines := strings.Split(content, "\n")
	var chunks []ConflictChunk

	lastConflictEnd := -1

	for i := 0; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "<<<<<<<") {
			chunkStart := i
			chunkEnd := i

			// 1. Find end of conflict
			for j := chunkEnd + 1; j < len(lines); j++ {
				if strings.HasPrefix(lines[j], ">>>>>>>") {
					chunkEnd = j
					break
				}
			}

			// 2. Relaxed Coalescing (6 lines max)
			for {
				nextConflict := -1
				lookaheadLimit := chunkEnd + 6
				if lookaheadLimit > len(lines) {
					lookaheadLimit = len(lines)
				}
				for j := chunkEnd + 1; j < lookaheadLimit; j++ {
					if strings.HasPrefix(lines[j], "<<<<<<<") {
						nextConflict = j
						break
					}
				}
				if nextConflict != -1 {
					chunkEnd = nextConflict
					for j := chunkEnd + 1; j < len(lines); j++ {
						if strings.HasPrefix(lines[j], ">>>>>>>") {
							chunkEnd = j
							break
						}
					}
				} else {
					break
				}
			}

			// 3. Dangling Bracket Swallower (Essential for diff3)
			for chunkEnd+1 < len(lines) {
				trimmed := strings.TrimSpace(lines[chunkEnd+1])
				if trimmed == "" || trimmed == "}" || trimmed == "};" {
					chunkEnd++
				} else {
					break
				}
			}

			// 4. AST Scope
			path := "Global Scope"
			for _, b := range blocks {
				if chunkStart >= b.StartLine && chunkEnd <= b.EndLine {
					path = fmt.Sprintf("%s %s", b.Type, b.Name)
				}
			}

			// 5. MICRO-PADDING (Exactly 3 lines to show boundaries, no more)
			dynamicPadding := 3 

			cbStart := chunkStart - dynamicPadding
			if cbStart < 0 { cbStart = 0 }
			if cbStart <= lastConflictEnd { cbStart = lastConflictEnd + 1 }
			ctxBefore := strings.Join(lines[cbStart:chunkStart], "\n")

			caEnd := chunkEnd + dynamicPadding
			if caEnd >= len(lines) { caEnd = len(lines) - 1 }
			for j := chunkEnd + 1; j <= caEnd; j++ {
				if strings.HasPrefix(lines[j], "<<<<<<<") {
					caEnd = j - 1
					break
				}
			}
			ctxAfter := strings.Join(lines[chunkEnd+1 : caEnd+1], "\n")

			targetCode := strings.Join(lines[chunkStart:chunkEnd+1], "\n")

			chunks = append(chunks, ConflictChunk{
				StartLine:     chunkStart,
				EndLine:       chunkEnd,
				Path:          path,
				TargetCode:    targetCode,
				ContextBefore: ctxBefore,
				ContextAfter:  ctxAfter,
			})

			lastConflictEnd = chunkEnd
			i = chunkEnd
		}
	}
	return chunks
}

func ApplyResolutions(content string, chunks []ConflictChunk, resolvedStrings []string) string {
	lines := strings.Split(content, "\n")

	// Process chunks in reverse order to maintain line number accuracy
	for i := len(chunks) - 1; i >= 0; i-- {
		chunk := chunks[i]
		resolvedCode := resolvedStrings[i]
		
		// Split the resolved code into lines, preserving empty lines
		resolvedLines := strings.Split(resolvedCode, "\n")
		
		// Handle edge case where resolved code might be empty
		if len(resolvedLines) == 1 && resolvedLines[0] == "" {
			resolvedLines = []string{}
		}

		// Get the parts before and after the conflict
		before := lines[:chunk.StartLine]
		var after []string
		if chunk.EndLine+1 < len(lines) {
			after = lines[chunk.EndLine+1:]
		}

		// PRECISE OVERLAP TRIMMER 
		// Remove duplicate lines at the beginning that match the end of 'before'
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

		// Remove duplicate lines at the end that match the beginning of 'after'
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

		// Combine all parts: before + resolved lines + after
		var newLines []string
		newLines = append(newLines, before...)
		newLines = append(newLines, resolvedLines...)
		newLines = append(newLines, after...)
		lines = newLines
	}
	
	// Join lines back together, handling the case where the original content
	// might or might not end with a newline
	result := strings.Join(lines, "\n")
	
	// If the original content ended with a newline, preserve it
	if len(content) > 0 && content[len(content)-1] == '\n' {
		result += "\n"
	}
	
	return result
}