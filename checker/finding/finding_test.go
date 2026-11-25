package finding

import (
	"strings"
	"testing"
)

func TestExitCodeFailsOnlyOnError(t *testing.T) {
	if (Report{}).ExitCode() != 0 {
		t.Fatal("empty report must pass")
	}
	w := Report{Findings: []Finding{{Severity: SevWarn}}}
	if w.ExitCode() != 0 {
		t.Fatal("warn-only must pass")
	}
	e := Report{Findings: []Finding{{Severity: SevError}}}
	if e.ExitCode() != 1 {
		t.Fatal("error must fail")
	}
}

func TestJSONKeepsBengaliUnescaped(t *testing.T) {
	r := Report{Findings: []Finding{{RuleID: "x", Severity: SevError, Message: "শিরোনাম নেই"}}}
	b, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "শিরোনাম নেই") {
		t.Fatalf("escaped: %s", b)
	}
	if !strings.Contains(string(b), `"next_action"`) {
		t.Fatal("missing next_action key")
	}
}

func TestJSONEmptySlicesAreArrays(t *testing.T) {
	b, err := Report{Mode: "check"}.JSON()
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Contains(s, "null") {
		t.Fatalf("null in output: %s", s)
	}
	if !strings.Contains(s, `"findings": []`) || !strings.Contains(s, `"not_verified": []`) {
		t.Fatalf("want empty arrays: %s", s)
	}
}

func TestSummaryListsNotVerified(t *testing.T) {
	s := Report{NotVerified: []string{"semantic quality of requirements"}}.Summary()
	if !strings.Contains(s, "Not verified by machine") {
		t.Fatal(s)
	}
}

func TestSummaryNoFindings(t *testing.T) {
	if s := (Report{}).Summary(); !strings.Contains(s, "no findings") {
		t.Fatal(s)
	}
}

func TestSummaryWithFindings(t *testing.T) {
	s := Report{Findings: []Finding{
		{RuleID: "r1", Severity: SevError, Location: "a.md:3", Message: "bad"},
		{RuleID: "r2", Severity: SevWarn, Location: "b.md", Message: "meh"},
	}}.Summary()
	for _, want := range []string{"error: 1", "warn: 1", "r1 a.md:3: bad", "r2 b.md: meh"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in %s", want, s)
		}
	}
}
