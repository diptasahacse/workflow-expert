package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"workflowkit/checker/approval"
	"workflowkit/checker/finding"
)

func synthCore(t *testing.T) []Rule {
	t.Helper()
	Builtins["test-core"] = func(*Context) []finding.Finding {
		return []finding.Finding{{RuleID: "test.core-hit", Severity: finding.SevError, Location: "x", Message: "core ran"}}
	}
	t.Cleanup(func() { delete(Builtins, "test-core") })
	return []Rule{{ID: "test.core", Check: "test-core", Severity: "error", Core: true, Enforces: "core things", NextAction: "fix_here"}}
}

func tempWithConfig(t *testing.T, cfg string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "workflow"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "workflow", "config.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func count(r finding.Report, id string) int {
	n := 0
	for _, f := range r.Findings {
		if f.RuleID == id {
			n++
		}
	}
	return n
}

func TestCoreRuleSeverityCannotBeOverridden(t *testing.T) {
	rules := synthCore(t)
	r, err := runWith(tempWithConfig(t, "severity:\n  test.core: warn\n"), "ci", nil, rules)
	if err != nil {
		t.Fatal(err)
	}
	hit, ok := find(r, "test.core-hit")
	if !ok || hit.Severity != finding.SevError {
		t.Fatalf("core severity changed: %+v", hit)
	}
	if count(r, "config.core-rule-override") != 1 {
		t.Fatalf("want one override finding: %v", r.Findings)
	}
	f, _ := find(r, "config.core-rule-override")
	if f.Severity != finding.SevError || f.NextAction != finding.DecisionNeeded || f.Location != "workflow/config.yaml" ||
		!strings.Contains(f.Message, "test.core") || !strings.Contains(f.Message, "severity") {
		t.Fatalf("bad finding %+v", f)
	}
	if r.ExitCode() != 1 {
		t.Fatal("exit code must stay 1")
	}
}

func TestCoreDisableAndSeverityOneFindingPerKind(t *testing.T) {
	rules := synthCore(t)
	r, err := runWith(tempWithConfig(t, "disable: [test.core, test.core]\nseverity:\n  test.core: warn\n"), "ci", nil, rules)
	if err != nil {
		t.Fatal(err)
	}
	if n := count(r, "config.core-rule-override"); n != 2 {
		t.Fatalf("want 2 override findings (disable, severity), got %d: %v", n, r.Findings)
	}
	msgs := ""
	for _, f := range r.Findings {
		if f.RuleID == "config.core-rule-override" {
			msgs += f.Message + "|"
		}
	}
	if !strings.Contains(msgs, "disable") || !strings.Contains(msgs, "severity") {
		t.Fatalf("kinds not distinct: %s", msgs)
	}
}

func TestInvalidConfigSeverityIgnored(t *testing.T) {
	for _, bad := range []string{"off", "warning", `""`} {
		r, err := Run(tempWithConfig(t, "severity:\n  graph.no-cycles: "+bad+"\n"), "ci", nil)
		if err != nil {
			t.Fatal(err)
		}
		f, ok := find(r, "config.invalid-severity")
		if !ok || count(r, "config.invalid-severity") != 1 {
			t.Fatalf("%s: want one invalid-severity: %v", bad, r.Findings)
		}
		if f.Severity != finding.SevError || f.NextAction != finding.FixHere || f.Location != "workflow/config.yaml" ||
			!strings.Contains(f.Message, "graph.no-cycles") || !strings.Contains(f.Message, strings.Trim(bad, `"`)) {
			t.Fatalf("%s: bad finding %+v", bad, f)
		}
	}
	// the override is ignored: the rule keeps its own severity
	root := tempWithConfig(t, "severity:\n  graph.no-cycles: off\n")
	_ = os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	for _, n := range []string{"D-001.md", "D-002.md"} {
		b, _ := os.ReadFile(filepath.Join("..", "testdata", "rules", "graph.no-cycles", "fail", "docs", n))
		_ = os.WriteFile(filepath.Join(root, "docs", n), b, 0o644)
	}
	r, _ := Run(root, "ci", nil)
	if f, ok := find(r, "graph.cycle"); !ok || f.Severity != finding.SevError {
		t.Fatalf("override not ignored: %+v", f)
	}
}

type want struct{ rule, loc string }

// runFixture runs the embedded ruleset on a fixture tree. Mode defaults to ci
// and comes from an optional mode.txt; the changed set is the optional
// changed.txt (one path per line). Git is faked deterministically: commit
// aaaa... (goodCommit) is signed by SHA256:leadkey, every other commit is
// unsigned.
func runFixture(dir string) (finding.Report, error) {
	old := NewGit
	fk := newFake()
	fk.mirror = dir // base revision = the fixture tree itself
	NewGit = func() approval.GitRunner { return fk }
	defer func() { NewGit = old }()
	mode := "ci"
	if b, err := os.ReadFile(filepath.Join(dir, "mode.txt")); err == nil {
		mode = strings.TrimSpace(string(b))
	}
	changed := []string{} // non-nil: an empty list means "no changes", not "unknown"
	if b, err := os.ReadFile(filepath.Join(dir, "changed.txt")); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				changed = append(changed, l)
			}
		}
	}
	return Run(dir, mode, changed)
}

func TestRuleFixturesBehave(t *testing.T) {
	expected := map[string][]want{
		"schema.valid":                {{"schema.invalid", "docs/D-001.md#/tier"}},
		"graph.unique-ids":            {{"graph.duplicate-id", "docs/a.md"}},
		"graph.refs-resolve":          {{"graph.dangling-ref", "docs/D-002.md"}},
		"graph.no-cycles":             {{"graph.cycle", "docs/D-001.md"}},
		"graph.superseded-dependency": {{"graph.superseded-dependency", "docs/D-002.md"}},
		"approval.valid":              {{"approval.invalid", "docs/D-001.md"}},
		"protect.paths":               {{"protect.changed", "workflow/roles.yaml"}},
	}
	for _, rule := range loadAllRules(t) {
		exp, ok := expected[rule.ID]
		if !ok {
			t.Fatalf("no expectations for %s", rule.ID)
		}
		base := filepath.Join("..", "testdata", "rules", rule.ID)
		r, err := runFixture(filepath.Join(base, "pass"))
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Findings) != 0 {
			t.Errorf("%s/pass: want no findings, got %v", rule.ID, r.Findings)
		}
		r, err = runFixture(filepath.Join(base, "fail"))
		if err != nil {
			t.Fatal(err)
		}
		var got []want
		for _, f := range r.Findings {
			got = append(got, want{f.RuleID, f.Location})
		}
		if len(got) != len(exp) {
			t.Errorf("%s/fail: want %v, got %v", rule.ID, exp, got)
			continue
		}
		for i := range exp {
			if got[i] != exp[i] {
				t.Errorf("%s/fail: want %v, got %v", rule.ID, exp, got)
				break
			}
		}
	}
}
