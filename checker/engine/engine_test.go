package engine

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"workflowkit/checker/finding"
)

func hasRule(r finding.Report, id string) bool {
	for _, f := range r.Findings {
		if f.RuleID == id {
			return true
		}
	}
	return false
}

func find(r finding.Report, id string) (finding.Finding, bool) {
	for _, f := range r.Findings {
		if f.RuleID == id {
			return f, true
		}
	}
	return finding.Finding{}, false
}

func loadAllRules(t *testing.T) []Rule {
	t.Helper()
	rules, err := LoadRules()
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 5 {
		t.Fatalf("want 5 rules, got %d", len(rules))
	}
	return rules
}

func mustRun(t *testing.T, root string) finding.Report {
	t.Helper()
	r, err := Run(root, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestLoadRulesSortedAndComplete(t *testing.T) {
	rules := loadAllRules(t)
	for i, r := range rules {
		if i > 0 && rules[i-1].ID >= r.ID {
			t.Errorf("rules not sorted: %s before %s", rules[i-1].ID, r.ID)
		}
		if r.Enforces == "" || r.Check == "" || r.Severity == "" || r.NextAction == "" || len(r.Emits) == 0 {
			t.Errorf("%s: incomplete rule %+v", r.ID, r)
		}
		if _, ok := Builtins[r.Check]; !ok {
			t.Errorf("%s: no builtin %q", r.ID, r.Check)
		}
	}
	if len(Builtins) != 5 {
		t.Errorf("want exactly 5 builtins, got %d", len(Builtins))
	}
}

func TestTunableRuleCanBeDisabled(t *testing.T) {
	if !hasRule(mustRun(t, "testdata/proj_override"), "graph.cycle") {
		t.Fatal("control project should report a cycle")
	}
	r := mustRun(t, "testdata/proj_cycle_disable")
	if hasRule(r, "graph.cycle") {
		t.Fatal("disabled rule still reported")
	}
	if hasRule(r, "config.core-rule-override") || hasRule(r, "config.unknown-rule") {
		t.Fatalf("unexpected config finding: %v", r.Findings)
	}
}

func TestCoreRuleCannotBeDisabled(t *testing.T) {
	Builtins["test-core"] = func(*Context) []finding.Finding {
		return []finding.Finding{{RuleID: "test.core-hit", Severity: finding.SevError, Location: "x", Message: "core ran"}}
	}
	t.Cleanup(func() { delete(Builtins, "test-core") })
	rules := []Rule{{ID: "test.core", Check: "test-core", Severity: "error", Core: true, Enforces: "core things", NextAction: "fix_here"}}
	r, err := runWith("testdata/proj_core_disable_synth", "ci", nil, rules)
	if err != nil {
		t.Fatal(err)
	}
	f, ok := find(r, "config.core-rule-override")
	if !ok {
		t.Fatal("override not reported")
	}
	if f.Severity != finding.SevError || f.NextAction != finding.DecisionNeeded || f.Location != "workflow/config.yaml" || !strings.Contains(f.Message, "test.core") {
		t.Fatalf("bad override finding: %+v", f)
	}
	if !hasRule(r, "test.core-hit") {
		t.Fatal("core rule did not run")
	}
	if r.ExitCode() != 1 {
		t.Fatal("override must fail the run")
	}
}

func TestEveryRuleHasPassAndFailFixtures(t *testing.T) {
	for _, rule := range loadAllRules(t) {
		for _, d := range []string{"pass", "fail"} {
			if _, err := os.Stat(filepath.Join("..", "testdata", "rules", rule.ID, d)); err != nil {
				t.Errorf("%s: missing %s fixture", rule.ID, d)
			}
		}
	}
}

func emitted(r finding.Report, rule Rule) int {
	n := 0
	for _, f := range r.Findings {
		for _, e := range rule.Emits {
			if f.RuleID == e {
				n++
			}
		}
	}
	return n
}

func TestRuleFixturesBehave(t *testing.T) {
	for _, rule := range loadAllRules(t) {
		for _, d := range []string{"pass", "fail"} {
			root := filepath.Join("..", "testdata", "rules", rule.ID, d)
			r, err := runWith(root, "ci", nil, []Rule{rule})
			if err != nil {
				t.Fatalf("%s/%s: %v", rule.ID, d, err)
			}
			n := emitted(r, rule)
			if d == "pass" && n != 0 {
				t.Errorf("%s/pass: unexpected findings %v", rule.ID, r.Findings)
			}
			if d == "fail" && n == 0 {
				t.Errorf("%s/fail: no finding emitted", rule.ID)
			}
		}
	}
}

func TestIgnoreGlobSkipsParsing(t *testing.T) {
	r := mustRun(t, "testdata/proj_ignore")
	f, ok := find(r, "doc.parse")
	if !ok || f.Location != "docs/superpowers/x.md" {
		t.Fatalf("want doc.parse for x.md, got %v", r.Findings)
	}
	r = mustRun(t, "testdata/proj_ignore_cfg")
	if len(r.Findings) != 0 {
		t.Fatalf("ignored file produced findings: %v", r.Findings)
	}
}

func TestStamping(t *testing.T) {
	r := mustRun(t, "testdata/proj_override")
	f, ok := find(r, "graph.cycle")
	if !ok {
		t.Fatal("no cycle finding")
	}
	if f.Severity != finding.SevWarn {
		t.Errorf("severity override not applied: %v", f.Severity)
	}
	if f.Enforces == "" {
		t.Errorf("enforces not stamped: %q", f.Enforces)
	}
	if f.NextAction != finding.FixHere {
		t.Errorf("next action: %v", f.NextAction)
	}
}

func TestEmitsFilterDropsOtherFindings(t *testing.T) {
	Builtins["test-wide"] = func(*Context) []finding.Finding {
		return []finding.Finding{{RuleID: "a.in"}, {RuleID: "a.out"}}
	}
	t.Cleanup(func() { delete(Builtins, "test-wide") })
	rules := []Rule{{ID: "a", Check: "test-wide", Severity: "error", Emits: []string{"a.in"}}}
	r, err := runWith(t.TempDir(), "ci", nil, rules)
	if err != nil {
		t.Fatal(err)
	}
	if !hasRule(r, "a.in") || hasRule(r, "a.out") {
		t.Fatalf("emits filter wrong: %v", r.Findings)
	}
	rules[0].Emits = nil
	r, _ = runWith(t.TempDir(), "ci", nil, rules)
	if !hasRule(r, "a.out") {
		t.Fatal("empty emits must not filter")
	}
}

func TestUnknownCheckIsError(t *testing.T) {
	_, err := runWith(t.TempDir(), "ci", nil, []Rule{{ID: "x.y", Check: "no-such-check", Severity: "error"}})
	if err == nil || !strings.Contains(err.Error(), "no-such-check") {
		t.Fatalf("want error naming the check, got %v", err)
	}
}

func TestMalformedRuleYAMLIsError(t *testing.T) {
	if _, err := parseRule("bad.yaml", []byte("id: [unterminated\n")); err == nil {
		t.Fatal("want error")
	}
}

func TestMalformedConfigIsError(t *testing.T) {
	if _, err := Run("testdata/proj_bad_config", "ci", nil); err == nil {
		t.Fatal("want error for malformed config")
	}
}

func TestUnknownRuleInConfig(t *testing.T) {
	r := mustRun(t, "testdata/proj_unknown_rule")
	n := 0
	for _, f := range r.Findings {
		if f.RuleID == "config.unknown-rule" {
			n++
			if f.Severity != finding.SevWarn || f.NextAction != finding.FixHere || f.Location != "workflow/config.yaml" {
				t.Errorf("bad finding %+v", f)
			}
		}
	}
	if n != 2 {
		t.Fatalf("want 2 unknown-rule findings, got %d: %v", n, r.Findings)
	}
	if r.ExitCode() != 0 {
		t.Fatal("warnings alone must not fail")
	}
}

func TestDeterministic(t *testing.T) {
	a := mustRun(t, "testdata/proj_override")
	b := mustRun(t, "testdata/proj_override")
	if !reflect.DeepEqual(a, b) {
		t.Fatal("reports differ between runs")
	}
}

func TestEmptyDirectory(t *testing.T) {
	r, err := Run(t.TempDir(), "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Findings) != 0 || r.ExitCode() != 0 || r.Mode != "ci" {
		t.Fatalf("%+v", r)
	}
	if len(r.NotVerified) < 3 {
		t.Fatalf("NotVerified: %v", r.NotVerified)
	}
}

func TestStampFillsEnforcesFromRule(t *testing.T) {
	Builtins["test-bare"] = func(*Context) []finding.Finding {
		return []finding.Finding{{RuleID: "b.hit", Location: "x", Message: "m"}}
	}
	t.Cleanup(func() { delete(Builtins, "test-bare") })
	rules := []Rule{{ID: "b", Check: "test-bare", Severity: "warn", Enforces: "the rule's promise", NextAction: "decision_needed"}}
	r, err := runWith(t.TempDir(), "ci", nil, rules)
	if err != nil {
		t.Fatal(err)
	}
	f := r.Findings[0]
	if f.Enforces != "the rule's promise" || f.Severity != finding.SevWarn || f.NextAction != finding.DecisionNeeded {
		t.Fatalf("%+v", f)
	}
}
