package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCLIExecution(t *testing.T) {
	// Define the paths to the test files
	baseFile := "testFiles/base.ts"
	localFile := "testFiles/local.ts"
	masterFile := "testFiles/master.ts"

	// Run the exact command: go run main.go <base> <local> <master>
	cmd := exec.Command("go", "run", "main.go", baseFile, localFile, masterFile)

	// Capture the output
	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	t.Logf("CLI Output:\n%s", outputStr)

	// We expect Mergiraf to fail on the logic overlap and trigger the LLM fallback
	if !strings.Contains(outputStr, "Escalating to LLM...") {
		t.Errorf("Expected CLI to trigger LLM fallback, but it did not. Output: %s", outputStr)
	}

	// If the command failed outright for an unexpected reason (other than our planned LLM exit)
	if err != nil && !strings.Contains(outputStr, "LLM") {
		t.Fatalf("Command execution failed unexpectedly: %v", err)
	}
}