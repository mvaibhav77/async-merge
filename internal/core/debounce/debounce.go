package debounce

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	MaxAttempts   = 3
	AttemptWindow = 10 * time.Minute
)

var (
	ErrTooManyAttempts = errors.New("too many attempts for this conflict")

	mu               sync.Mutex
	overrideCacheDir string // set in tests only
)

type entry struct {
	AttemptCount int       `json:"attempt_count"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func Key(mergirafOutput string) string {
	hash := sha256.Sum256([]byte(mergirafOutput))
	return hex.EncodeToString(hash[:])
}

func CheckAndIncrement(key string) error {
	mu.Lock()
	defer mu.Unlock()

	now := time.Now()
	e, err := loadEntry(key)
	if err != nil {
		return err
	}

	if e.ExpiresAt.IsZero() || now.After(e.ExpiresAt) {
		e = entry{ExpiresAt: now.Add(AttemptWindow)}
	}

	if e.AttemptCount >= MaxAttempts {
		return ErrTooManyAttempts
	}

	e.AttemptCount++
	return saveEntry(key, e)
}

// SetCacheDirForTest redirects debounce storage. Callers must clear via t.Cleanup.
func SetCacheDirForTest(dir string) {
	mu.Lock()
	defer mu.Unlock()
	overrideCacheDir = dir
}

func cacheDir() string {
	if overrideCacheDir != "" {
		_ = os.MkdirAll(overrideCacheDir, 0755)
		return overrideCacheDir
	}
	if env := os.Getenv("ASYNC_MERGE_DEBOUNCE_DIR"); env != "" {
		_ = os.MkdirAll(env, 0755)
		return env
	}

	userCache, err := os.UserCacheDir()
	if err != nil {
		userCache = os.TempDir()
	}
	dir := filepath.Join(userCache, "async-merge", "debounce")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func entryPath(key string) string {
	return filepath.Join(cacheDir(), key+".json")
}

func loadEntry(key string) (entry, error) {
	data, err := os.ReadFile(entryPath(key))
	if err != nil {
		if os.IsNotExist(err) {
			return entry{}, nil
		}
		return entry{}, fmt.Errorf("read debounce entry: %w", err)
	}

	var e entry
	if err := json.Unmarshal(data, &e); err != nil {
		return entry{}, fmt.Errorf("parse debounce entry: %w", err)
	}
	return e, nil
}

func saveEntry(key string, e entry) error {
	data, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("marshal debounce entry: %w", err)
	}

	path := entryPath(key)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("write debounce entry: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("commit debounce entry: %w", err)
	}
	return nil
}
