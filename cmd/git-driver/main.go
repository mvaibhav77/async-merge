package main

import (
	"os"

	"async-merge/internal/core/engine"
)

func main() {
	// Git: %O ancestor, %A current (write result here), %B other, %P pathname.
	// %P is required for language detection — %A/%O/%B are extension-less temps.
	// BYOK: LLM keys come from the process environment (no .env autoload).
	os.Exit(engine.RunGitMerge(os.Args[1:]))
}
