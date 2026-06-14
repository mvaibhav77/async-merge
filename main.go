package main

import (
	"fmt"
	"os"

	"async-merge/internal/merge"

	_ "github.com/joho/godotenv/autoload"
)

func main() {
	if err := merge.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}