package schema

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"workflowkit/checker/doc"
)

func load(t *testing.T, p string) doc.Doc {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	d, err := doc.Parse(p, data)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestValidDecisionPasses(t *testing.T) {
	if f := Validate(load(t, "testdata/decision_ok.md")); len(f) != 0 {
		t.Fatal(f)
	}
}

func TestMissingTierIsInvalid(t *testing.T) {
	f := Validate(load(t, "testdata/decision_no_tier.md"))
	if len(f) != 1 || f[0].RuleID != "schema.invalid" || !strings.HasSuffix(f[0].Location, "#/tier") {
		t.Fatal(f)
	}
	if f[0].Location != "testdata/decision_no_tier.md#/tier" || f[0].Severity != "error" || f[0].NextAction != "fix_here" {
		t.Fatal(f)
	}
}

func TestUnquotedDateIsAccepted(t *testing.T) {
	if f := Validate(load(t, "testdata/decision_date.md")); len(f) != 0 {
		t.Fatal(f)
	}
}

func TestUnknownAndMissingSchemaVersion(t *testing.T) {
	if f := Validate(load(t, "testdata/decision_v9.md")); len(f) != 1 || f[0].RuleID != "schema.unknown" {
		t.Fatal(f)
	}
	if f := Validate(load(t, "testdata/no_schema.md")); len(f) != 1 || f[0].RuleID != "schema.missing-version" {
		t.Fatal(f)
	}
}

func TestUnsafeSchemaNameIsUnknown(t *testing.T) {
	if f := Validate(load(t, "testdata/decision_traversal.md")); len(f) != 1 || f[0].RuleID != "schema.unknown" {
		t.Fatal(f)
	}
	d := doc.Doc{Path: "x.md", Fields: map[string]any{"schema": 5}}
	if f := Validate(d); len(f) != 1 || f[0].RuleID != "schema.unknown" {
		t.Fatal(f)
	}
}

func TestRealDecisionsValidate(t *testing.T) {
	docs, bad := doc.LoadDirs("../..", []string{"docs/decisions"})
	if len(bad) != 0 || len(docs) != 6 {
		t.Fatal(len(docs), bad)
	}
	for _, d := range docs {
		if f := Validate(d); len(f) != 0 {
			t.Fatal(d.Path, f)
		}
	}
}

func TestBadValuesGiveOneFindingEach(t *testing.T) {
	d := load(t, "testdata/decision_ok.md")
	d.Fields["id"] = "X-1"
	d.Fields["status"] = "bogus"
	f := Validate(d)
	if len(f) != 2 || f[0].Location != "testdata/decision_ok.md#/id" || f[1].Location != "testdata/decision_ok.md#/status" {
		t.Fatal(f)
	}
	for _, x := range f {
		if x.RuleID != "schema.invalid" {
			t.Fatal(f)
		}
	}
}

func TestSeveralMissingPropertiesGiveOneFindingEach(t *testing.T) {
	p := "testdata/decision_multi_missing.md"
	f := Validate(load(t, p))
	want := []string{p + "#/assumptions", p + "#/reversibility", p + "#/tier"}
	if len(f) != len(want) {
		t.Fatal(f)
	}
	for i, x := range f {
		if x.RuleID != "schema.invalid" || x.Location != want[i] {
			t.Fatal(f)
		}
	}
}

func TestFindingOrderIsStable(t *testing.T) {
	d := load(t, "testdata/decision_multi_missing.md")
	d.Fields["id"] = "X-1"
	d.Fields["status"] = "bogus"
	first := Validate(d)
	if len(first) != 5 {
		t.Fatal(first)
	}
	for i := 0; i < 50; i++ {
		if got := Validate(d); !reflect.DeepEqual(got, first) {
			t.Fatalf("run %d differs:\n%v\n%v", i, got, first)
		}
	}
}
