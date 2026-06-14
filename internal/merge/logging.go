package merge

import (
	"fmt"
	"os"
)

func logInfo(message string) {
	fmt.Fprintf(os.Stderr, "async-merge: %s\n", message)
}

func logError(message string) {
	fmt.Fprintf(os.Stderr, "async-merge: error: %s\n", message)
}