package syntax

import (
	"strings"
	"testing"
)

func TestUniversalASTValidation(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		code     string
		want     bool
	}{
		// 1. TYPESCRIPT
		{
			name:     "Valid TypeScript",
			filename: "app.ts",
			code:     `export const add = (a: number, b: number) => { return a + b; };`,
			want:     true,
		},
		{
			name:     "Invalid TypeScript (Missing Brace)",
			filename: "app.ts",
			code:     `export const add = (a: number, b: number) => { return a + b; `,
			want:     false,
		},

		// 2. GOLANG
		{
			name:     "Valid Go",
			filename: "main.go",
			// FIX: Swapped backticks for double quotes so \n is parsed correctly
			code:     "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"Hello\") }",
			want:     true,
		},
		{
			name:     "Invalid Go (Missing Parenthesis)",
			filename: "main.go",
			// FIX: Swapped backticks for double quotes
			code:     "package main\nimport \"fmt\"\nfunc main() { fmt.Println(\"Hello\" }",
			want:     false,
		},

		// 3. PYTHON
		{
			name:     "Valid Python",
			filename: "script.py",
			code:     "def hello():\n    print('world')\n\nhello()",
			want:     true,
		},
		{
			name:     "Invalid Python (Bad Indentation / Syntax)",
			filename: "script.py",
			code:     "def hello():\nprint('world'\n", // Missing closing paren and bad indent
			want:     false,
		},

		// 4. GRACEFUL BYPASSES (Text, Markdown, JSON)
		// These do not have AST parsers in our switch statement, so they should ALWAYS return true.
		{
			name:     "Markdown Bypass",
			filename: "README.md",
			code:     `# Title\n\n<<<<<<< HEAD\nSome conflicting text\n=======\nOther text\n>>>>>>> master`,
			want:     true, 
		},
		{
			name:     "JSON Bypass",
			filename: "config.json",
			code:     `{ "broken_json": "missing_quotes }`, // Even if broken, we bypass because we didn't load a JSON AST
			want:     true,
		},
		{
			name:     "Plain Text Bypass",
			filename: "notes.txt",
			code:     `Just some random text with symbols !@#$%^&*()`,
			want:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidSyntax(tt.code, tt.filename)
			if got != tt.want {
				t.Errorf("IsValidSyntax() for %s = %v, want %v", tt.filename, got, tt.want)
			}
			ok, _ := ValidateSyntax(tt.code, tt.filename)
			if ok != tt.want {
				t.Errorf("ValidateSyntax() for %s = %v, want %v", tt.filename, ok, tt.want)
			}
		})
	}
}

func TestValidateSyntax_ReturnsIssue(t *testing.T) {
	ok, issue := ValidateSyntax(`export const x = {`, "app.ts")
	if ok {
		t.Fatal("expected invalid syntax")
	}
	if issue == "" {
		t.Fatal("expected non-empty issue message")
	}
	if !strings.Contains(issue, "line") {
		t.Fatalf("expected line number in issue, got %q", issue)
	}
}