package debounce

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testSetup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	SetCacheDirForTest(dir)
	t.Cleanup(func() { SetCacheDirForTest("") })
	return dir
}

func TestKeyStable(t *testing.T) {
	a := Key("<<<<<<< local\n=======\n>>>>>>> master")
	b := Key("<<<<<<< local\n=======\n>>>>>>> master")
	if a != b {
		t.Fatalf("Key() not stable: %q vs %q", a, b)
	}
	if Key("other") == a {
		t.Fatal("different output should produce different key")
	}
}

func TestAllowUnderCap(t *testing.T) {
	testSetup(t)
	key := Key("conflict-a")

	for i := 1; i <= MaxAttempts; i++ {
		if err := CheckAndIncrement(key); err != nil {
			t.Fatalf("attempt %d: unexpected error: %v", i, err)
		}
	}
}

func TestBlockAtCap(t *testing.T) {
	testSetup(t)
	key := Key("conflict-b")

	for i := 0; i < MaxAttempts; i++ {
		if err := CheckAndIncrement(key); err != nil {
			t.Fatalf("attempt %d should succeed: %v", i+1, err)
		}
	}

	err := CheckAndIncrement(key)
	if !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("expected ErrTooManyAttempts, got %v", err)
	}
}

func TestWindowReset(t *testing.T) {
	dir := testSetup(t)
	key := Key("conflict-c")

	for i := 0; i < MaxAttempts; i++ {
		if err := CheckAndIncrement(key); err != nil {
			t.Fatalf("attempt %d should succeed: %v", i+1, err)
		}
	}
	if err := CheckAndIncrement(key); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("4th attempt should be blocked: %v", err)
	}

	path := filepath.Join(dir, key+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read entry: %v", err)
	}

	var e entry
	if err := json.Unmarshal(data, &e); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	e.ExpiresAt = time.Now().Add(-time.Second)
	updated, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(path, updated, 0644); err != nil {
		t.Fatalf("write expired entry: %v", err)
	}

	if err := CheckAndIncrement(key); err != nil {
		t.Fatalf("after window expiry should allow: %v", err)
	}
}

func TestIndependentKeys(t *testing.T) {
	testSetup(t)
	keyA := Key("conflict-x")
	keyB := Key("conflict-y")

	for i := 0; i < MaxAttempts; i++ {
		if err := CheckAndIncrement(keyA); err != nil {
			t.Fatalf("keyA attempt %d: %v", i+1, err)
		}
	}
	if err := CheckAndIncrement(keyA); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("keyA should be capped: %v", err)
	}
	if err := CheckAndIncrement(keyB); err != nil {
		t.Fatalf("keyB should be independent: %v", err)
	}
}
