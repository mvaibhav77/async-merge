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
  cmd := exec.Command("go", "run", "./cmd/async-merge/main.go", baseFile, localFile, masterFile)

  // Capture the output. CombinedOutput captures both stdout and stderr (where logInfo writes)
  output, err := cmd.CombinedOutput()
  outputStr := string(output)

  t.Logf("CLI Output:\n%s", outputStr)

  // We expect Mergiraf to fail on the logic overlap and trigger the LLM fallback
  // Looking for the new logInfo message you added
  if !strings.Contains(outputStr, "requesting semantic resolution") {
    t.Errorf("Expected CLI to trigger language model fallback, but it did not. Output: %s", outputStr)
  }

  // Our script exits with 0 on a successful merge. If err != nil, something broke.
  if err != nil {
    t.Fatalf("Command execution failed unexpectedly: %v\nOutput: %s", err, outputStr)
  }
}