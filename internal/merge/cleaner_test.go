package merge

import (
	"testing"
)

func TestCleanLLMOutput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "Perfect XML Tags",
			input: "<merged>\nconst x = 10;\n</merged>",
			want:  "const x = 10;",
		},
		{
			name:  "XML Tags with Markdown inside",
			input: "<merged>\n```python\nprint('hello')\n```\n</merged>",
			want:  "print('hello')",
		},
		{
			name:  "Lazy LLM (Only Markdown Fences)",
			input: "Here is your code:\n```go\npackage main\n```",
			want:  "package main",
		},
		{
			name:  "Raw Code Output (No tags or fences)",
			input: "def test(): pass",
			want:  "def test(): pass",
		},
		{
			name:  "XML Tags with Extra Text Outside",
			input: "Sure! Here is the merged code:\n<merged>\nlet a = 1;\n</merged>\nHope this helps!",
			want:  "let a = 1;",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanLLMOutput(tt.input)
			if got != tt.want {
				t.Errorf("cleanLLMOutput() = %q, want %q", got, tt.want)
			}
		})
	}
}