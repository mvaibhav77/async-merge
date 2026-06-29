package ui

import (
	"sync"
	"testing"
	"time"
)

func TestInitDoesNotDeadlock(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := Init("test.ts"); err != nil {
			t.Errorf("Init: %v", err)
		}
		Close()
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Init deadlocked")
	}
}

func TestConcurrentLogging(t *testing.T) {
	if err := Init("concurrent.ts"); err != nil {
		t.Fatal(err)
	}
	defer Close()

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			Userf("user %d", n)
			Filef("file %d", n)
		}(i)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent logging deadlocked")
	}
}
