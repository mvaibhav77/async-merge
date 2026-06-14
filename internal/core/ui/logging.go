package ui

import (
	"fmt"
	"os"
)

func LogInfo(message string) {
	fmt.Fprintf(os.Stderr, "async-merge: %s\n", message)
}

func LogError(message string) {
	fmt.Fprintf(os.Stderr, "async-merge: error: %s\n", message)
}