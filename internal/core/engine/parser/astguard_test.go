package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"async-merge/internal/core/syntax"
)

func TestMemberKeys_SkipsAnonymous(t *testing.T) {
	blocks := []CodeBlock{
		{Type: "method_definition", Name: "foo", StartLine: 0, EndLine: 5},
		{Type: "method_definition", Name: "anonymous", StartLine: 6, EndLine: 10},
	}
	keys := MemberKeys(blocks)
	if len(keys) != 1 {
		t.Fatalf("expected 1 key, got %d", len(keys))
	}
	if _, ok := keys["method_definition foo"]; !ok {
		t.Error("expected method_definition foo in keys")
	}
}

func TestUnionMemberKeys(t *testing.T) {
	a := []CodeBlock{{Type: "method_definition", Name: "foo", StartLine: 0, EndLine: 1}}
	b := []CodeBlock{{Type: "method_definition", Name: "bar", StartLine: 0, EndLine: 1}}
	c := []CodeBlock{{Type: "method_definition", Name: "foo", StartLine: 0, EndLine: 1}}

	union := UnionMemberKeys(a, b, c)
	if len(union) != 2 {
		t.Fatalf("expected 2 unique keys, got %d", len(union))
	}
}

func TestMissingMembers_DetectsDroppedMethod(t *testing.T) {
	merged := []byte(`class BillingService {
  public pauseSubscription(): void {}
  public auditSystemHealth(): boolean { return true; }
}`)
	expected := map[MemberKey]struct{}{
		"method_definition pauseSubscription":     {},
		"method_definition syncCustomerProfile":   {},
		"method_definition auditSystemHealth":     {},
	}

	missing, err := MissingMembers(merged, "test.ts", expected)
	if err != nil {
		t.Fatalf("MissingMembers error: %v", err)
	}
	if len(missing) != 1 || missing[0] != "method_definition syncCustomerProfile" {
		t.Fatalf("expected syncCustomerProfile missing, got %v", missing)
	}
}

func TestMissingMembers_AllPresent(t *testing.T) {
	merged := []byte(`class BillingService {
  public pauseSubscription(): void {}
  public syncCustomerProfile(userId: string): void {}
  public auditSystemHealth(): boolean { return true; }
}`)
	expected := map[MemberKey]struct{}{
		"method_definition pauseSubscription":   {},
		"method_definition syncCustomerProfile": {},
		"method_definition auditSystemHealth":   {},
	}

	missing, err := MissingMembers(merged, "test.ts", expected)
	if err != nil {
		t.Fatalf("MissingMembers error: %v", err)
	}
	if len(missing) != 0 {
		t.Fatalf("expected no missing members, got %v", missing)
	}
}

func TestBillingFixtureUnionIncludesSyncCustomerProfile(t *testing.T) {
	root := findRepoRoot(t)
	fx := filepath.Join(root, "test", "fixtures", "billing")
	read := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fx, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return data
	}

	tsParser := syntax.GetSitterParser("billing.ts")
	if tsParser == nil {
		t.Fatal("expected TypeScript parser")
	}

	baseBlocks, err := MapCleanFile(tsParser, read("base.ts"))
	if err != nil {
		t.Fatalf("map base: %v", err)
	}
	localBlocks, err := MapCleanFile(tsParser, read("local.ts"))
	if err != nil {
		t.Fatalf("map local: %v", err)
	}
	masterBlocks, err := MapCleanFile(tsParser, read("master.ts"))
	if err != nil {
		t.Fatalf("map master: %v", err)
	}

	union := UnionMemberKeys(baseBlocks, localBlocks, masterBlocks)

	required := []MemberKey{
		"method_definition syncCustomerProfile",
		"method_definition cancelSubscription",
		"method_definition processPayment",
		"method_definition dispatchWebhook",
		"class_declaration BillingService",
	}
	for _, key := range required {
		if _, ok := union[key]; !ok {
			t.Errorf("billing union missing %q", key)
		}
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repo root")
		}
		dir = parent
	}
}

func TestMissingMembers_TwoClassesSameMethodName(t *testing.T) {
	merged := []byte(`class ServiceA {
  public handle(): void {}
}
class ServiceB {
  public handle(): void {}
}`)
	expected := map[MemberKey]struct{}{
		"ServiceA method_definition handle": {},
		"ServiceB method_definition handle": {},
	}

	missing, err := MissingMembers(merged, "test.ts", expected)
	if err != nil {
		t.Fatalf("MissingMembers error: %v", err)
	}
	if len(missing) != 0 {
		t.Fatalf("expected both handles present, missing: %v", missing)
	}

	mergedOneMissing := []byte(`class ServiceA {
  public handle(): void {}
}
class ServiceB {}`)
	missing, err = MissingMembers(mergedOneMissing, "test.ts", expected)
	if err != nil {
		t.Fatalf("MissingMembers error: %v", err)
	}
	if len(missing) != 1 {
		t.Fatalf("expected 1 missing, got %v", missing)
	}
}

func TestMemberPresent_QualifiedAndUnqualified(t *testing.T) {
	actual := map[MemberKey]struct{}{
		"BillingService method_definition foo": {},
		"method_definition foo":                {},
	}
	if !memberPresent(actual, "method_definition foo") {
		t.Fatal("unqualified expected should match")
	}
	if !memberPresent(actual, "BillingService method_definition foo") {
		t.Fatal("qualified expected should match")
	}
}

func TestFormatMissingMembers(t *testing.T) {
	got := FormatMissingMembers([]MemberKey{"method_definition foo", "method_definition bar"})
	if !strings.Contains(got, "method_definition foo") || !strings.Contains(got, "method_definition bar") {
		t.Errorf("unexpected format: %q", got)
	}
}
