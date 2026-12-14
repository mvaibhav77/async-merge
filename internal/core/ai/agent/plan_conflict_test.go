package agent

import "testing"

func TestPlanFromConflict_ExclusiveIdents(t *testing.T) {
	block := `<<<<<<< ours
function retry() { return 1; }
=======
function timeout() { return 2; }
>>>>>>> theirs
`
	p := PlanFromConflict(block)
	if !contains(p.KeepOurs, "retry") {
		t.Fatalf("KeepOurs = %v", p.KeepOurs)
	}
	if !contains(p.KeepTheirs, "timeout") {
		t.Fatalf("KeepTheirs = %v", p.KeepTheirs)
	}
}

func TestPlanFromConflict_IgnoresStringLiterals(t *testing.T) {
	block := `<<<<<<< local
  return "hi " + name;
=======
  return "hey " + name;
>>>>>>> master
`
	p := PlanFromConflict(block)
	if contains(p.KeepOurs, "hi") || contains(p.KeepTheirs, "hey") {
		t.Fatalf("string contents should not be plan symbols: %+v", p)
	}
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}
