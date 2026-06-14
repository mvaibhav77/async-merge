package engine

import (
	"testing"
)

func TestIsLockFile(t *testing.T) {
	tests := []struct {
		filename string
		want     bool
	}{
		{"package-lock.json", true},
		{"frontend/yarn.lock", true},
		{"backend/go.sum", true},
		{"poetry.lock", true},
		{"pnpm-lock.yaml", true},
		{"package.json", false}, // standard JSON, should be merged
		{"main.go", false},
		{"config.yaml", false},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			got := isLockFile(tt.filename)
			if got != tt.want {
				t.Errorf("isLockFile(%q) = %v, want %v", tt.filename, got, tt.want)
			}
		})
	}
}