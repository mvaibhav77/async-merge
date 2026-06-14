package main

import (
	"fmt"
	"os"


	"async-merge/internal/core/engine"
  
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	if err := engine.Run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}