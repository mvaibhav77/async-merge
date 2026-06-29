package syntax

import (
	"testing"
)

func TestIsSupportedLanguage(t *testing.T) {
	tests := []struct {
		filename string
		want     bool
	}{
		{"app.ts", true},
		{"Component.tsx", true},
		{"main.go", true},
		{"script.py", true},
		{"Dockerfile", true},
		{"README.md", false},
		{"config.json", false},
		{"notes.txt", false},
		{"data.yaml", false},
		{"package-lock.json", false},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			got := IsSupportedLanguage(tt.filename)
			if got != tt.want {
				t.Errorf("IsSupportedLanguage(%q) = %v, want %v", tt.filename, got, tt.want)
			}
		})
	}
}
