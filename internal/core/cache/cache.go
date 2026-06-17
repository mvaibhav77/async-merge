package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

// getCacheDir resolves a safe OS-level directory for storing cached resolutions.
func getCacheDir() string {
	userCache, err := os.UserCacheDir()
	if err != nil {
		userCache = os.TempDir() // Fallback if UserCacheDir fails
	}
	dir := filepath.Join(userCache, "async-merge", "resolutions")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

// generateKey creates a deterministic SHA-256 hash of the prompt.
func generateKey(prompt string) string {
	hash := sha256.Sum256([]byte(prompt))
	return hex.EncodeToString(hash[:])
}

// Get checks if a valid resolution exists for the given prompt.
func Get(prompt string) (string, bool) {
	key := generateKey(prompt)
	path := filepath.Join(getCacheDir(), key+".txt")

	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return string(data), true
}

// Set saves a successful, syntax-validated resolution to the cache.
func Set(prompt string, response string) error {
	key := generateKey(prompt)
	path := filepath.Join(getCacheDir(), key+".txt")

	return os.WriteFile(path, []byte(response), 0644)
}