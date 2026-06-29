package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	logMu    sync.Mutex
	logFile  *os.File
	logReady bool
)

func Init(localFile string) error {
	logMu.Lock()
	defer logMu.Unlock()

	if logReady {
		return nil
	}

	userCache, err := os.UserCacheDir()
	if err != nil {
		userCache = os.TempDir()
	}
	dir := filepath.Join(userCache, "async-merge")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create log dir: %w", err)
	}

	path := filepath.Join(dir, "async-merge.log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil
	}

	logFile = f
	logReady = true
	appendFileLocked(fmt.Sprintf("--- merge session: %s (%s) ---", localFile, time.Now().Format(time.RFC3339)))
	return nil
}

func Close() {
	logMu.Lock()
	defer logMu.Unlock()
	if logFile != nil {
		_ = logFile.Close()
		logFile = nil
	}
	logReady = false
}

func User(msg string) {
	fmt.Fprintf(os.Stderr, "async-merge  %s\n", msg)
}

func Userf(format string, args ...any) {
	User(fmt.Sprintf(format, args...))
}

func File(msg string) {
	logMu.Lock()
	defer logMu.Unlock()
	appendFileLocked(msg)
}

func Filef(format string, args ...any) {
	File(fmt.Sprintf(format, args...))
}

func Both(msg string) {
	User(msg)
	logMu.Lock()
	defer logMu.Unlock()
	appendFileLocked(msg)
}

func Bothf(format string, args ...any) {
	Both(fmt.Sprintf(format, args...))
}

func appendFileLocked(msg string) {
	if logFile == nil {
		return
	}
	ts := time.Now().Format(time.RFC3339)
	_, _ = fmt.Fprintf(logFile, "[%s] %s\n", ts, msg)
}
