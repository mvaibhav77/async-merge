package agent

import "testing"

func TestParseModelOutput_ToolCall(t *testing.T) {
	raw := `<tool_call>{"name":"validate_syntax","arguments":{"code":"x"}}</tool_call>`
	got := parseModelOutput(raw)
	if len(got.ToolCalls) != 1 || got.ToolCalls[0].Name != "validate_syntax" {
		t.Fatalf("got %+v", got)
	}
	if got.ToolCalls[0].Arguments != `{"code":"x"}` {
		t.Fatalf("args = %q", got.ToolCalls[0].Arguments)
	}
}

func TestParseModelOutput_MergedFinal(t *testing.T) {
	raw := "noise\n<merged>\nreturn 1;\n</merged>\n"
	got := parseModelOutput(raw)
	if !got.Final() {
		t.Fatalf("expected final, got tools %+v", got.ToolCalls)
	}
	if got.Content != "return 1;" {
		t.Fatalf("content = %q", got.Content)
	}
}

func TestResolveModel_Step(t *testing.T) {
	m := &ResolveModel{Resolve: func(prompt string) (string, error) {
		if prompt == "" {
			t.Fatal("empty prompt")
		}
		return "<merged>ok</merged>", nil
	}}
	got, err := m.Step([]Message{{Role: RoleUser, Content: "hi"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.Content != "ok" {
		t.Fatalf("got %q", got.Content)
	}
}
