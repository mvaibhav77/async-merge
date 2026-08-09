package main

import (
	"fmt"
	"os"

	"async-merge/internal/config"
	"async-merge/internal/core/engine"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	// godotenv init already ran; fill gaps from ~/.config/async-merge/config.
	if err := config.ApplyToEnv(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "setup" {
		if err := config.RunSetup(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	if err := engine.Run(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
