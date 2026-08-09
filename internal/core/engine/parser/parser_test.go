package parser

import (
	"errors"
	"os"
	"strings"
	"testing"
)

var processOrderBlocks = []CodeBlock{
	{Type: "class_declaration", Name: "OrderService", StartLine: 0, EndLine: 30},
	{Type: "method_definition", Name: "processOrder", StartLine: 5, EndLine: 20},
	{Type: "method_definition", Name: "cancelOrder", StartLine: 22, EndLine: 28},
}

func TestExtractChunks_SingleConflict(t *testing.T) {
	content := `class OrderService {
  processOrder() {
<<<<<<< HEAD
    const a = 1;
=======
    const b = 2;
>>>>>>> master
  }
}`

	chunks := ExtractChunks(content, processOrderBlocks)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}

	c := chunks[0]
	if c.MarkerStart != 2 || c.MarkerEnd != 6 {
		t.Errorf("marker range = %d-%d, want 2-6", c.MarkerStart, c.MarkerEnd)
	}
	if c.StartLine != c.MarkerStart || c.EndLine != c.MarkerEnd {
		t.Error("StartLine/EndLine should alias marker bounds")
	}
	if strings.Contains(c.ContextBefore, "<<<<<<<") || strings.Contains(c.ContextAfter, "<<<<<<<") {
		t.Error("context should not contain conflict markers")
	}
	if !strings.Contains(c.TargetCode, "<<<<<<<") {
		t.Error("target should contain conflict markers")
	}
}

func TestExtractChunks_CoalesceSameScope(t *testing.T) {
	content := `class OrderService {
  processOrder() {
    const setup = true;
<<<<<<< HEAD
    const a = 1;
=======
    const b = 2;
>>>>>>> master
    const mid = true;
<<<<<<< HEAD
    return a;
=======
    return b;
>>>>>>> master
  }
}`

	chunks := ExtractChunks(content, processOrderBlocks)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 separate chunks (clean code between), got %d", len(chunks))
	}
	if chunks[0].Path != "method_definition processOrder" {
		t.Errorf("chunk 0 scope = %q", chunks[0].Path)
	}
}

func TestExtractChunks_CoalesceAdjacentBlankLines(t *testing.T) {
	os.Setenv("ASYNC_MERGE_COALESCE_LINES", "1")
	t.Cleanup(func() { os.Unsetenv("ASYNC_MERGE_COALESCE_LINES") })

	content := `class OrderService {
  processOrder() {
<<<<<<< HEAD
    const a = 1;
=======
    const b = 2;
>>>>>>> master

<<<<<<< HEAD
    return a;
=======
    return b;
>>>>>>> master
  }
}`

	chunks := ExtractChunks(content, processOrderBlocks)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 coalesced chunk for adjacent conflicts, got %d", len(chunks))
	}
	if !strings.Contains(chunks[0].TargetCode, "<<<<<<<") {
		t.Error("coalesced target should contain both conflict blocks")
	}
}

func TestExtractChunks_NoCoalesceAcrossCleanMethod(t *testing.T) {
	blocks := []CodeBlock{
		{Type: "class_declaration", Name: "BillingService", StartLine: 0, EndLine: 100},
		{Type: "method_definition", Name: "pauseSubscription", StartLine: 10, EndLine: 20},
		{Type: "method_definition", Name: "syncCustomerProfile", StartLine: 22, EndLine: 24},
		{Type: "method_definition", Name: "resumeSubscription", StartLine: 26, EndLine: 35},
	}
	content := `class BillingService {
<<<<<<< HEAD
  public pauseSubscription(): void {
=======
  public pauseSubscription(id: string): void {
>>>>>>> master
  }

  public syncCustomerProfile(userId: string): void {
    console.log("Syncing profile...", userId);
  }

<<<<<<< HEAD
  public resumeSubscription(): void {
=======
  public resumeSubscription(id: string): void {
>>>>>>> master
  }
}`

	chunks := ExtractChunks(content, blocks)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks (no coalesce across syncCustomerProfile), got %d", len(chunks))
	}
}

func TestExtractChunks_SeparateDifferentScopes(t *testing.T) {
	content := `class OrderService {
  processOrder() {
<<<<<<< HEAD
    const a = 1;
=======
    const b = 2;
>>>>>>> master
  }
  cancelOrder() {
<<<<<<< HEAD
    return false;
=======
    return true;
>>>>>>> master
  }
}`

	chunks := ExtractChunks(content, processOrderBlocks)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}
	if chunks[0].Path != "method_definition processOrder" {
		t.Errorf("chunk 0 scope = %q", chunks[0].Path)
	}
	if chunks[1].Path != "method_definition cancelOrder" {
		t.Errorf("chunk 1 scope = %q", chunks[1].Path)
	}
}

func TestExtractChunks_DanglingBraceInContextAfter(t *testing.T) {
	content := `class OrderService {
  processOrder() {
<<<<<<< HEAD
    const a = 1;
=======
    const b = 2;
>>>>>>> master
  }
}`

	chunks := ExtractChunks(content, processOrderBlocks)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}

	c := chunks[0]
	if c.MarkerEnd != 6 {
		t.Errorf("marker end = %d, want 6 (no bracket swallow)", c.MarkerEnd)
	}
	if !strings.Contains(c.ContextAfter, "}") {
		t.Errorf("ContextAfter should include closing brace, got %q", c.ContextAfter)
	}
}

func TestApplyResolutions_ThreeIndependentChunks(t *testing.T) {
	content := `line0
<<<<<<< HEAD
a
=======
b
>>>>>>> master
line5
<<<<<<< HEAD
c
=======
d
>>>>>>> master
line10
<<<<<<< HEAD
e
=======
f
>>>>>>> master
line15`

	chunks := ExtractChunks(content, nil)
	if len(chunks) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}

	resolved := []string{"merged_a", "merged_c", "merged_e"}
	result, err := ApplyResolutions(content, chunks, resolved)
	if err != nil {
		t.Fatalf("ApplyResolutions failed: %v", err)
	}
	if strings.Contains(result, "<<<<<<<") {
		t.Error("result should not contain conflict markers")
	}
	for _, want := range []string{"merged_a", "merged_c", "merged_e"} {
		if !strings.Contains(result, want) {
			t.Errorf("result missing %q:\n%s", want, result)
		}
	}
}

func TestSanitizeResolvedCode_StripsMarkers(t *testing.T) {
	chunk := ConflictChunk{
		TargetCode:    "<<<<<<< HEAD\nx\n=======\ny\n>>>>>>> master",
		ContextBefore: "",
		ContextAfter:  "",
	}
	lines := sanitizeResolvedCode("<<<<<<< HEAD\nresolved\n=======\n>>>>>>> master", chunk)
	for _, line := range lines {
		if isConflictMarkerLine(line) {
			t.Errorf("marker line not stripped: %q", line)
		}
	}
	if len(lines) != 1 || lines[0] != "resolved" {
		t.Errorf("got lines %v, want [resolved]", lines)
	}
}

func TestSanitizeResolvedCode_StripsEchoedContext(t *testing.T) {
	chunk := ConflictChunk{
		TargetCode:    "<<<<<<< HEAD\nx\n>>>>>>> master",
		ContextBefore: "  const setup = true;",
		ContextAfter:  "  return value;",
	}
	resolved := "  const setup = true;\n  const merged = 1;\n  return value;"
	lines := sanitizeResolvedCode(resolved, chunk)
	if len(lines) != 1 || lines[0] != "  const merged = 1;" {
		t.Errorf("got %v, want only merged line", lines)
	}
}

func TestSanitizeResolvedCode_CapsExpansion(t *testing.T) {
	chunk := ConflictChunk{
		TargetCode:    "<<<<<<< HEAD\nx\n>>>>>>> master",
		ContextBefore: "",
		ContextAfter:  "  trailing();",
	}
	var b strings.Builder
	b.WriteString("line1\nline2\nline3\nline4\nline5\nline6\n")
	b.WriteString("  trailing();")
	lines := sanitizeResolvedCode(b.String(), chunk)
	if len(lines) > 15 {
		t.Errorf("expected capped output, got %d lines", len(lines))
	}
}

func TestApplyResolutions_StripsEchoedContext(t *testing.T) {
	content := `before
<<<<<<< HEAD
old
=======
old2
>>>>>>> master
after`

	chunks := ExtractChunks(content, nil)
	resolved := []string{"before\nmerged\nafter"}
	result, err := ApplyResolutions(content, chunks, resolved)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Count(result, "before") > 1 {
		t.Errorf("duplicate before line in result:\n%s", result)
	}
	if !strings.Contains(result, "merged") {
		t.Errorf("missing merged content:\n%s", result)
	}
}

func TestApplyResolutions_LeftoverMarkersError(t *testing.T) {
	content := `<<<<<<< HEAD
x
=======
y
>>>>>>> master`

	chunks := ExtractChunks(content, nil)
	resolved := []string{"still <<<<<<< HEAD\nbad"}
	_, err := ApplyResolutions(content, chunks, resolved)
	if !errors.Is(err, ErrLeftoverConflictMarkers) {
		t.Errorf("expected ErrLeftoverConflictMarkers, got %v", err)
	}
}

func TestResolveScope_InnermostBlock(t *testing.T) {
	blocks := processOrderBlocks
	contextText := "class OrderService {\n  processOrder() {\n    const x = 1;\n  }"
	got := resolveScope(contextText, blocks)
	want := "method_definition processOrder"
	if got != want {
		t.Errorf("resolveScope() = %q, want %q", got, want)
	}
}

func TestResolveScopeInConflictBlock(t *testing.T) {
	blocks := []CodeBlock{
		{Type: "class_declaration", Name: "BillingService", StartLine: 0, EndLine: 100},
		{Type: "method_definition", Name: "listActiveSubscriptions", StartLine: 10, EndLine: 12},
		{Type: "method_definition", Name: "calculateProration", StartLine: 14, EndLine: 20},
	}
	lines := strings.Split(`  public listActiveSubscriptions(): Subscription[] {
    return [];
  }
<<<<<<< HEAD
  public calculateProration(plan: Plan): number {
=======
  public calculateProration(plan: Plan, user: User): number {
>>>>>>> master
    return 0;
  }`, "\n")

	ms, me := 3, 7
	got := resolveScopeForConflict(lines, ms, me, blocks, 8)
	want := "method_definition calculateProration"
	if got != want {
		t.Errorf("scope = %q, want %q", got, want)
	}
}

func TestTrimOrphanTailClosers_TemplateLiteralKeepsClose(t *testing.T) {
	// Regression: ${name} contains { } and used to look like a balanced whole-function
	// replacement, which stripped the real closing brace after a single-line return.
	resolved := []string{
		"  return `Hi there, ${name} — from master.` + ` Hello, ${name}!` + ` Greetings, ${name} — from async-merge-other.`;",
	}
	after := []string{"}", ""}

	trimmed := trimOrphanTailClosers(resolved, after)
	if len(trimmed) == 0 || strings.TrimSpace(trimmed[0]) != "}" {
		t.Fatalf("function closing brace should remain after template-literal return, got %v", trimmed)
	}
}

func TestApplyResolutions_TemplateLiteralReturnKeepsFunctionClose(t *testing.T) {
	content := "/** smoke */\n" +
		"export function greet(name: string): string {\n" +
		"<<<<<<< HEAD\n" +
		"  return `Hi there, ${name} — from master.`;\n" +
		"||||||| base\n" +
		"  return `Hello, ${name}!`;\n" +
		"=======\n" +
		"  return `Greetings, ${name} — from async-merge-other.`;\n" +
		">>>>>>> master\n" +
		"}\n"

	chunks := ExtractChunks(content, nil)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}
	resolved := []string{
		"return `Hi there, ${name} — from master.` + ` Hello, ${name}!` + ` Greetings, ${name} — from async-merge-other.`;",
	}
	result, err := ApplyResolutions(content, chunks, resolved)
	if err != nil {
		t.Fatalf("ApplyResolutions: %v", err)
	}
	open := strings.Count(stripJSStrings(result), "{")
	closeN := strings.Count(stripJSStrings(result), "}")
	if open != closeN {
		t.Fatalf("unbalanced braces open=%d close=%d:\n%s", open, closeN, result)
	}
	if !strings.HasSuffix(strings.TrimSpace(result), "}") {
		t.Fatalf("expected file to end with function close:\n%s", result)
	}
}

func TestTrimOrphanTailClosers_BalancedFunction(t *testing.T) {
	resolved := strings.Split(`public async processPayment(user: User): Promise<boolean> {
    while (attempts < 3) {
      try {
        return true;
      } catch (e: any) {
        return false;
      }
    }
    return false;
  }`, "\n")
	after := []string{"    }", "  }", "", "  public dispatchWebhook() {", "    return;"}

	trimmed := trimOrphanTailClosers(resolved, after)
	if len(trimmed) < 2 || trimmed[0] != "  public dispatchWebhook() {" {
		t.Fatalf("expected orphan closers stripped, got %v", trimmed)
	}
}

func TestTrimOrphanTailClosers_InterfaceFieldsKeepsClose(t *testing.T) {
	resolved := []string{
		"  id: string;",
		"  userId: string;",
		"  churnReason?: string;",
	}
	after := []string{"}", "", "export class Database {"}

	trimmed := trimOrphanTailClosers(resolved, after)
	if len(trimmed) == 0 || trimmed[0] != "}" {
		t.Fatalf("interface closing brace should remain, got %v", trimmed)
	}
}

func TestApplyResolutions_ProcessPaymentOrphanTails(t *testing.T) {
	content := `export class BillingService {
<<<<<<< local
  public async processPayment(user: User): Promise<boolean> {
    try {
      return true;
    } catch (e: any) {
      return false;
||||||| base
    public processPayment(user: User): boolean {
        return false;
=======
    public processPayment(user: User): boolean {
        return false;
>>>>>>> master
    }
  }

  public dispatchWebhook(): void {
    return;
  }
}`

	chunks := ExtractChunks(content, nil)
	if len(chunks) != 1 {
		t.Fatalf("expected 1 chunk, got %d", len(chunks))
	}

	resolved := []string{`  public async processPayment(user: User): Promise<boolean> {
    try {
      return true;
    } catch (e: any) {
      return false;
    }
  }`}

	result, err := ApplyResolutions(content, chunks, resolved)
	if err != nil {
		t.Fatalf("ApplyResolutions failed: %v", err)
	}
	if strings.Contains(result, "<<<<<<<") {
		t.Error("leftover conflict markers")
	}
	if !strings.Contains(result, "dispatchWebhook") {
		t.Errorf("dispatchWebhook should remain after payment resolution:\n%s", result)
	}
	depth := 0
	for _, line := range strings.Split(result, "\n") {
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth < 0 {
			t.Fatalf("unbalanced braces at line %q", line)
		}
	}
	if depth != 0 {
		t.Fatalf("final brace depth = %d, result:\n%s", depth, result)
	}
}

func TestTrimOrphanTailClosers_UnderClosedTakesOutermost(t *testing.T) {
	resolved := strings.Split(`public async processPayment(): Promise<boolean> {
    while (true) {
      try {
        return true;
      } catch (e: any) {
        return false;
      }
    }
    return false;`, "\n")
	after := []string{"    }", "  }", "", "  public dispatchWebhook() {"}

	trimmed := trimOrphanTailClosers(resolved, after)
	if len(trimmed) < 2 || trimmed[0] != "  }" {
		t.Fatalf("expected outermost closer only, got %v", trimmed)
	}
}

func TestShouldCoalesce(t *testing.T) {
	if shouldCoalesce("method_definition foo", "method_definition bar", 0, 0) {
		t.Error("expected no coalesce for different scope")
	}
	if shouldCoalesce("Global Scope", "Global Scope", 0, 0) {
		t.Error("expected no coalesce for global scope")
	}
	if !shouldCoalesce("method_definition foo", "method_definition foo", 0, 0) {
		t.Error("expected coalesce for touching conflicts when max gap is 0")
	}
	if shouldCoalesce("method_definition foo", "method_definition foo", 1, 0) {
		t.Error("expected no coalesce when gap exceeds max")
	}
}
