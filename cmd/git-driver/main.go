package main

import (
	"fmt"
	"os"

	"async-merge/internal/config"
	"async-merge/internal/core/engine"
)

func main() {
	// Git: %O ancestor, %A current (write result here), %B other, %P pathname.
	// BYOK: process env overrides ~/.config/async-merge/config (no .env autoload).
	if err := config.ApplyToEnv(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(engine.RunGitMerge(os.Args[1:]))
}
