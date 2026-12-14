package agent

import (
	"strings"
	"testing"
)

func TestFileMemory_Chunk2SeesChunk1Decision(t *testing.T) {
	mem := &FileMemory{}
	mem.Remember(Plan{KeepOurs: []string{"retry"}, KeepTheirs: []string{"timeout"}}.Summary())

	chunk2 := []Message{
		{Role: RoleSystem, Content: "merge engine"},
		{Role: RoleUser, Content: "resolve conflict 2"},
	}
	opened := WithFileMemory(chunk2, mem)

	if len(opened) != 2 {
		t.Fatalf("len = %d", len(opened))
	}
	user := opened[1]
	if user.Role != RoleUser {
		t.Fatalf("role = %s", user.Role)
	}
	if !strings.Contains(user.Content, "Prior merge decisions") {
		t.Fatalf("missing prior decisions header: %q", user.Content)
	}
	if !strings.Contains(user.Content, "kept retry from ours, timeout from theirs") {
		t.Fatalf("chunk 2 opening messages missing chunk 1 decision: %q", user.Content)
	}
	if !strings.Contains(user.Content, "resolve conflict 2") {
		t.Fatalf("original user content lost: %q", user.Content)
	}
}

func TestFileMemory_EmptyNoChange(t *testing.T) {
	msgs := []Message{{Role: RoleUser, Content: "only"}}
	got := WithFileMemory(msgs, &FileMemory{})
	if got[0].Content != "only" {
		t.Fatalf("got %q", got[0].Content)
	}
}
