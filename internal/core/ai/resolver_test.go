package ai

import "testing"

func TestResolveFunc(t *testing.T) {
	var r Resolver = ResolveFunc(func(prompt string) (string, error) {
		return "ok:" + prompt, nil
	})
	got, err := r.Resolve("x")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ok:x" {
		t.Fatalf("got %q", got)
	}
}
