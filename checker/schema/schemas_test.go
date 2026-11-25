package schema

import (
	"strings"
	"testing"
)

func checkPair(t *testing.T, name, field string) {
	t.Helper()
	if f := Validate(load(t, "testdata/"+name+"_ok.md")); len(f) != 0 {
		t.Fatal(f)
	}
	p := "testdata/" + name + "_bad.md"
	f := Validate(load(t, p))
	if len(f) != 1 || f[0].RuleID != "schema.invalid" || !strings.HasSuffix(f[0].Location, "#/"+field) {
		t.Fatal(f)
	}
}

func TestVisionSchema(t *testing.T)         { checkPair(t, "vision", "size") }
func TestPlanSchema(t *testing.T)           { checkPair(t, "plan", "level") }
func TestApprovalRecordSchema(t *testing.T) { checkPair(t, "approval", "commit") }
func TestRoleSchema(t *testing.T)           { checkPair(t, "role", "never") }
func TestNoteSchema(t *testing.T)           { checkPair(t, "note", "kind") }

func TestApprovedByMissingRef(t *testing.T) {
	p := "testdata/decision_approved_by_no_ref.md"
	f := Validate(load(t, p))
	if len(f) != 1 || f[0].RuleID != "schema.invalid" || f[0].Location != p+"#/approved_by/0/ref" {
		t.Fatal(f)
	}
}
