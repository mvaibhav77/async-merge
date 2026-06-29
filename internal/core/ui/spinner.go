package ui

import (
	"fmt"
	"os"
	"sync"
	"time"
)

func StartSpinner(message string) func(finalMessage string) {
	done := make(chan struct{})
	var once sync.Once
	frames := []rune{'|', '/', '-', '\\'}

	go func() {
		ticker := time.NewTicker(120 * time.Millisecond)
		defer ticker.Stop()
		frameIndex := 0

		fmt.Fprintf(os.Stderr, "async-merge    %s ", message)
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				fmt.Fprintf(os.Stderr, "\rasync-merge    %s %c", message, frames[frameIndex%len(frames)])
				frameIndex++
			}
		}
	}()

	return func(finalMessage string) {
		once.Do(func() {
			close(done)
			time.Sleep(10 * time.Millisecond)
			fmt.Fprintf(os.Stderr, "\r\033[Kasync-merge    %s\n", finalMessage)
		})
	}
}
