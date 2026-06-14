package main

import (
	"async-merge/internal/core/engine"
	"os"
)

func main() {
	// Git passes %O (ancestor), %A (current), %B (other)
	// We pipe these directly into the core engine.
	engine.RunGitMerge(os.Args)
}