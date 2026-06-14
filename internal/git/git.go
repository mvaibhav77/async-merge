package git

import (
	"fmt"
	// "os/exec"
)

// Install registers the async-merge driver in the global .gitconfig
func Install() error {
	// We will implement the actual `git config` commands here later
	fmt.Println("Registering Git Driver...")
	return nil
}