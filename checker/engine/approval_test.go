package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"workflowkit/checker/approval"
	"workflowkit/checker/finding"
	"workflowkit/checker/protect"
)

const (
	goodCommit   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	badCommit    = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	attackCommit = "cccccccccccccccccccccccccccccccccccccccc"
	fpr          = "SHA256:leadkey"
	attackerFpr  = "SHA256:attacker"
)

// fakeGit is a deterministic GitRunner that records every call.
//   - log: a good signature for sigs[commit], "N" (unsigned) for any other commit.
//   - ls-tree / show: serve the trust-anchor files at the base revision from
//     base (path -> content), or from the working tree under mirror when set.
type fakeGit struct {
	base    map[string]string
	mirror  string
	sigs    map[string]string
	calls   [][]string
	err     error // returned by every ls-tree when set
	showErr error // returned by every show when set
}

func (f *fakeGit) baseFile(path string) (string, bool) {
	if f.mirror != "" {
		b, err := os.ReadFile(filepath.Join(f.mirror, filepath.FromSlash(path)))
		return string(b), err == nil
	}
	s, ok := f.base[path]
	return s, ok
}

func (f *fakeGit) Run(dir string, args ...string) (string, error) {
	f.calls = append(f.calls, append([]string(nil), args...))
	switch args[0] {
	case "ls-tree":
		if f.err != nil {
			return "", f.err
		}
		path := args[len(args)-1]
		if _, ok := f.baseFile(path); ok {
			return path + "\n", nil
		}
		return "", nil
	case "show":
		if f.showErr != nil {
			return "", f.showErr
		}
		path := args[1][strings.Index(args[1], ":")+1:]
		if s, ok := f.baseFile(path); ok {
			return s, nil
		}
		return "", errors.New("no such path at base")
	}
	if fp, ok := f.sigs[args[len(args)-1]]; ok {
		return "G\n" + fp + "\n", nil
	}
	return "N\n\n", nil
}

func (f *fakeGit) gitCalls() int { return len(f.calls) }

func newFake() *fakeGit {
	return &fakeGit{sigs: map[string]string{goodCommit: fpr, attackCommit: attackerFpr}}
}

func installFake(t *testing.T, f *fakeGit) *fakeGit {
	t.Helper()
	old := NewGit
	NewGit = func() approval.GitRunner { return f }
	t.Cleanup(func() { NewGit = old })
	return f
}

// useFakeGit installs a fake whose base revision has no trust-anchor files.
func useFakeGit(t *testing.T) *fakeGit { return installFake(t, newFake()) }

// useMirrorGit installs a fake whose base revision equals the working tree at root.
func useMirrorGit(t *testing.T, root string) *fakeGit {
	f := newFake()
	f.mirror = root
	return installFake(t, f)
}

func TestMain(m *testing.M) {
	// Never reach real git from engine tests: default to a fake with an empty base.
	NewGit = func() approval.GitRunner { return newFake() }
	os.Exit(m.Run())
}

func put(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func decisionDoc(id, status string) string {
	return "---\nschema: decision@1\nid: " + id + "\ntitle: T\nstatus: " + status +
		"\ntier: minor\nreversibility: reversible\ndepends_on: []\nsupersedes: []\ndrivers: []\nassumptions: []\n---\n\nBody\n"
}

func recordDoc(id, target, role, commit string) string {
	return "---\nschema: approval-record@1\nid: " + id + "\ntarget: " + target + "\nrole: " + role +
		"\ncommit: " + commit + "\ndate: 2026-01-02\n---\n\nRecord\n"
}

const rolesYAML = "roles:\n  tech-lead: [\"" + fpr + "\"]\n"

func approvedProject(t *testing.T, record string) string {
	t.Helper()
	root := t.TempDir()
	put(t, root, "workflow/roles.yaml", rolesYAML)
	put(t, root, "docs/decisions/D-001.md", decisionDoc("D-001", "approved"))
	if record != "" {
		put(t, root, "docs/approvals/AP-001.md", record)
	}
	return root
}

func locs(r finding.Report, id string) []string {
	var out []string
	for _, f := range r.Findings {
		if f.RuleID == id {
			out = append(out, f.Location)
		}
	}
	return out
}

func TestApprovedDocWithoutValidRecordFails(t *testing.T) {
	useFakeGit(t)
	r := mustRun(t, approvedProject(t, ""))
	f, ok := find(r, "approval.invalid")
	if !ok || count(r, "approval.invalid") != 1 {
		t.Fatalf("want one approval.invalid: %v", r.Findings)
	}
	if f.Location != "docs/decisions/D-001.md" || f.Severity != finding.SevError || f.NextAction != finding.DecisionNeeded ||
		!strings.Contains(f.Message, "D-001") || !strings.Contains(f.Message, "no approval record") {
		t.Fatalf("bad finding %+v", f)
	}
}

func TestApprovedDocWithValidRecordPasses(t *testing.T) {
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", goodCommit))
	useMirrorGit(t, root)
	r := mustRun(t, root)
	if hasRule(r, "approval.invalid") {
		t.Fatalf("unexpected: %v", r.Findings)
	}
}

func TestUnsignedRecordStillFails(t *testing.T) {
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", badCommit))
	useMirrorGit(t, root)
	r := mustRun(t, root)
	f, ok := find(r, "approval.invalid")
	if !ok || !strings.Contains(f.Message, "unsigned") {
		t.Fatalf("want unsigned reason: %v", r.Findings)
	}
	r, err := Run(root, "ci", []string{"docs/decisions/D-001.md", "docs/approvals/AP-001.md"})
	if err != nil {
		t.Fatal(err)
	}
	if got := locs(r, "protect.changed"); len(got) != 1 || got[0] != "docs/decisions/D-001.md" {
		t.Fatalf("unsigned record must not satisfy protect: %v", r.Findings)
	}
}

func TestWrongRoleKeyReported(t *testing.T) {
	root := approvedProject(t, recordDoc("AP-001", "D-001", "ghost-role", goodCommit))
	useMirrorGit(t, root)
	r := mustRun(t, root)
	f, ok := find(r, "approval.invalid")
	if !ok || !strings.Contains(f.Message, "key_not_in_role") {
		t.Fatalf("want key_not_in_role: %v", r.Findings)
	}
}

func TestRecordForOtherTargetDoesNotCount(t *testing.T) {
	root := approvedProject(t, recordDoc("AP-001", "D-999", "tech-lead", goodCommit))
	useMirrorGit(t, root)
	r := mustRun(t, root)
	f, ok := find(r, "approval.invalid")
	if !ok || !strings.Contains(f.Message, "no approval record") {
		t.Fatalf("want no-record finding: %v", r.Findings)
	}
}

func TestMissingRolesFileFailsClosed(t *testing.T) {
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", goodCommit))
	useMirrorGit(t, root)
	if err := os.Remove(filepath.Join(root, "workflow", "roles.yaml")); err != nil {
		t.Fatal(err)
	}
	if !hasRule(mustRun(t, root), "approval.invalid") {
		t.Fatal("approved doc must fail without roles file")
	}
}

func TestMalformedRolesFileIsCheckerError(t *testing.T) {
	root := approvedProject(t, "")
	put(t, root, "workflow/roles.yaml", "roles: [unclosed\n")
	useMirrorGit(t, root)
	if _, err := Run(root, "ci", []string{}); err == nil {
		t.Fatal("want error")
	}
}

func TestDraftDocsAndRecordsNeedNoApproval(t *testing.T) {
	useFakeGit(t)
	root := t.TempDir()
	put(t, root, "docs/decisions/D-001.md", decisionDoc("D-001", "draft"))
	put(t, root, "docs/approvals/AP-001.md", recordDoc("AP-001", "D-001", "tech-lead", badCommit))
	if hasRule(mustRun(t, root), "approval.invalid") {
		t.Fatal("unexpected approval.invalid")
	}
}

func TestEmptyFieldRecordsFailClosed(t *testing.T) {
	for _, rec := range []string{
		recordDoc("AP-001", "D-001", "tech-lead", `""`),
		recordDoc("AP-001", "D-001", `""`, goodCommit),
		"---\nschema: approval-record@1\nid: AP-001\ntarget: D-001\n---\n\nRecord\n",
	} {
		root := approvedProject(t, rec)
		// even a roles file with an empty-name role must not help
		put(t, root, "workflow/roles.yaml", "roles:\n  \"\": [\""+fpr+"\"]\n  tech-lead: [\""+fpr+"\"]\n")
		useMirrorGit(t, root)
		if !hasRule(mustRun(t, root), "approval.invalid") {
			t.Fatalf("incomplete record satisfied approved doc: %q", rec)
		}
	}
	// protected change: incomplete records never unlock
	for _, rec := range []string{
		recordDoc("AP-001", "D-001", "tech-lead", `""`),
		recordDoc("AP-001", "D-001", `""`, goodCommit),
		recordDoc("AP-001", `""`, "tech-lead", goodCommit),
	} {
		root := t.TempDir()
		put(t, root, "workflow/roles.yaml", "roles:\n  \"\": [\""+fpr+"\"]\n  tech-lead: [\""+fpr+"\"]\n")
		put(t, root, "docs/approvals/AP-001.md", rec)
		useMirrorGit(t, root)
		r, err := Run(root, "ci", []string{"workflow/roles.yaml", "docs/approvals/AP-001.md"})
		if err != nil {
			t.Fatal(err)
		}
		if !hasRule(r, "protect.changed") {
			t.Fatalf("incomplete record unlocked protected path: %q", rec)
		}
	}
}

func TestProtectedChangeNeedsApproval(t *testing.T) {
	useFakeGit(t)
	root := t.TempDir()
	put(t, root, "workflow/roles.yaml", rolesYAML)
	r, err := Run(root, "ci", []string{"workflow/roles.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	f, ok := find(r, "protect.changed")
	if !ok || f.Location != "workflow/roles.yaml" || f.Severity != finding.SevError || f.NextAction != finding.DecisionNeeded ||
		!strings.Contains(f.Message, "workflow/roles.yaml") {
		t.Fatalf("want protect.changed: %v", r.Findings)
	}
	// precommit also checks
	r, _ = Run(root, "precommit", []string{"workflow/roles.yaml"})
	if !hasRule(r, "protect.changed") {
		t.Fatal("precommit must check")
	}
}

func TestProtectedChangeWithValidRecordPasses(t *testing.T) {
	root := t.TempDir()
	put(t, root, "workflow/roles.yaml", rolesYAML)
	put(t, root, "docs/approvals/AP-001.md", recordDoc("AP-001", "workflow/roles.yaml", "tech-lead", goodCommit))
	useMirrorGit(t, root)
	r, err := Run(root, "ci", []string{`Workflow\Roles.yaml`, `docs\Approvals\AP-001.md`})
	if err != nil {
		t.Fatal(err)
	}
	if hasRule(r, "protect.changed") {
		t.Fatalf("unexpected: %v", r.Findings)
	}
	// the record exists but is not part of the changed set: does not count
	r, _ = Run(root, "ci", []string{"workflow/roles.yaml"})
	if !hasRule(r, "protect.changed") {
		t.Fatal("record outside the changed set must not count")
	}
}

func TestProtectedCheckSkippedInLocalMode(t *testing.T) {
	useFakeGit(t)
	r, err := Run(t.TempDir(), "local", []string{"workflow/roles.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	if hasRule(r, "protect.changed") {
		t.Fatalf("local mode must skip: %v", r.Findings)
	}
	r, _ = Run(t.TempDir(), "local", nil)
	if hasRule(r, "protect.unknown-changes") {
		t.Fatal("local mode must not need a changed list")
	}
}

func TestUnprotectedChangeProducesNothing(t *testing.T) {
	useFakeGit(t)
	r, _ := Run(t.TempDir(), "ci", []string{"notes/readme.txt"})
	if hasRule(r, "protect.changed") {
		t.Fatalf("unexpected: %v", r.Findings)
	}
}

func TestTraversalChangeIsProtected(t *testing.T) {
	useFakeGit(t)
	r, _ := Run(t.TempDir(), "ci", []string{"notes/../x.txt"})
	if !hasRule(r, "protect.changed") {
		t.Fatal("traversal path must be protected")
	}
}

func TestPatternsFallBackToDefaultsAndOnlyAdd(t *testing.T) {
	root := t.TempDir()
	f := useMirrorGit(t, root)
	r, _ := Run(root, "ci", []string{"workflow/x.json"})
	if !hasRule(r, "protect.changed") {
		t.Fatal("default patterns should protect workflow/**")
	}
	if len(protect.DefaultPatterns) != 1 {
		t.Fatal("defaults changed")
	}
	put(t, root, "workflow/protected-paths.yaml", "patterns: [only/**]\n")
	r, _ = Run(root, "ci", []string{"workflow/x.json", "only/a", "free/b"})
	if got := locs(r, "protect.changed"); len(got) != 2 || got[0] != "only/a" || got[1] != "workflow/x.json" {
		t.Fatalf("custom patterns add to defaults: %v", r.Findings)
	}
	put(t, root, "workflow/protected-paths.yaml", "patterns: nope\n")
	if _, err := Run(root, "ci", []string{}); err == nil {
		t.Fatal("malformed patterns must be a checker error")
	}
	_ = f
}

func TestApprovalAndProtectRulesAreCore(t *testing.T) {
	useFakeGit(t)
	root := tempWithConfig(t, "disable: [approval.valid]\nseverity:\n  protect.paths: warn\n")
	put(t, root, "docs/decisions/D-001.md", decisionDoc("D-001", "approved"))
	r, err := Run(root, "ci", []string{"workflow/x.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	if n := count(r, "config.core-rule-override"); n != 2 {
		t.Fatalf("want 2 override findings: %v", r.Findings)
	}
	a, ok := find(r, "approval.invalid")
	p, ok2 := find(r, "protect.changed")
	if !ok || !ok2 || a.Severity != finding.SevError || p.Severity != finding.SevError {
		t.Fatalf("core rules must still run at error severity: %v", r.Findings)
	}
}

// ATTACK 1: a change adds the attacker's key to roles.yaml and brings a record
// signed by it. Roles must come from the base revision, so this still fails.
func TestAttackNewKeyInHeadRolesDoesNotUnlock(t *testing.T) {
	f := newFake()
	f.base = map[string]string{"workflow/roles.yaml": rolesYAML}
	installFake(t, f)
	root := t.TempDir()
	put(t, root, "workflow/roles.yaml", rolesYAML+"  attacker: [\""+attackerFpr+"\"]\n")
	put(t, root, "docs/approvals/AP-001.md", recordDoc("AP-001", "D-001", "attacker", attackCommit))
	put(t, root, "docs/decisions/D-001.md", decisionDoc("D-001", "draft"))
	r, err := RunWithOptions(root, "ci", []string{"workflow/roles.yaml", "docs/approvals/AP-001.md"}, Options{Base: "origin/main"})
	if err != nil {
		t.Fatal(err)
	}
	if got := locs(r, "protect.changed"); len(got) != 1 || got[0] != "workflow/roles.yaml" {
		t.Fatalf("attack must be caught: %v", r.Findings)
	}
	wantCalls := [][]string{
		{"ls-tree", "-r", "--name-only", "origin/main", "--", "workflow/roles.yaml"},
		{"show", "origin/main:workflow/roles.yaml"},
		{"ls-tree", "-r", "--name-only", "origin/main", "--", "workflow/protected-paths.yaml"},
	}
	for i, w := range wantCalls {
		if i >= len(f.calls) || strings.Join(f.calls[i], " ") != strings.Join(w, " ") {
			t.Fatalf("call %d: want %v got %v", i, w, f.calls)
		}
	}
	// same attack against an approved doc
	root2 := approvedProject(t, recordDoc("AP-001", "D-001", "attacker", attackCommit))
	put(t, root2, "workflow/roles.yaml", rolesYAML+"  attacker: [\""+attackerFpr+"\"]\n")
	r, _ = RunWithOptions(root2, "ci", []string{}, Options{Base: "origin/main"})
	if !hasRule(r, "approval.invalid") {
		t.Fatal("approved doc must not be unlocked by head-only key")
	}
}

// ATTACK 2: the head protected-paths.yaml drops everything it can.
func TestAttackHeadPatternsCannotRemoveProtection(t *testing.T) {
	useFakeGit(t)
	root := t.TempDir()
	put(t, root, "workflow/protected-paths.yaml", "patterns: [nothing/**]\n")
	r, err := Run(root, "ci", []string{"workflow/roles.yaml", "workflow/protected-paths.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	if got := locs(r, "protect.changed"); len(got) != 2 {
		t.Fatalf("defaults must still protect: %v", r.Findings)
	}
	// and a base file that lists nothing useful adds nothing but cannot remove
	f := newFake()
	f.base = map[string]string{"workflow/protected-paths.yaml": "patterns: []\n"}
	installFake(t, f)
	r, _ = Run(root, "ci", []string{"workflow/roles.yaml"})
	if !hasRule(r, "protect.changed") {
		t.Fatal("empty base patterns must not remove default protection")
	}
}

func TestBaseFileAbsentMeansEmptyRolesAndDefaultPatterns(t *testing.T) {
	f := useFakeGit(t) // empty base
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", goodCommit))
	r, err := Run(root, "precommit", []string{"docs/decisions/D-001.md", "workflow/x.yaml"})
	if err != nil {
		t.Fatal(err)
	}
	if !hasRule(r, "approval.invalid") {
		t.Fatal("empty roles must fail approved docs")
	}
	if got := locs(r, "protect.changed"); len(got) != 1 || got[0] != "workflow/x.yaml" {
		t.Fatalf("default patterns must apply and a doc absent at base is not protected: %v", r.Findings)
	}
	if got := strings.Join(f.calls[0], " "); got != "ls-tree -r --name-only HEAD -- workflow/roles.yaml" {
		t.Fatalf("precommit default base must be HEAD: %s", got)
	}
	for _, c := range f.calls {
		if c[0] == "show" {
			t.Fatalf("absent files must not be shown: %v", f.calls)
		}
	}
}

func TestDefaultBaseForCI(t *testing.T) {
	f := useFakeGit(t)
	if _, err := Run(t.TempDir(), "ci", []string{}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(f.calls[0], " "); got != "ls-tree -r --name-only origin/main -- workflow/roles.yaml" {
		t.Fatalf("ci default base must be origin/main: %s", got)
	}
}

func TestLsTreeErrorIsCheckerError(t *testing.T) {
	f := newFake()
	f.err = errors.New("bad revision")
	installFake(t, f)
	if _, err := Run(t.TempDir(), "ci", []string{}); err == nil {
		t.Fatal("want error when the base cannot be read")
	}
}

func TestUnknownChangesIsReported(t *testing.T) {
	useFakeGit(t)
	for _, mode := range []string{"ci", "precommit"} {
		r, err := Run(t.TempDir(), mode, nil)
		if err != nil {
			t.Fatal(err)
		}
		f, ok := find(r, "protect.unknown-changes")
		if !ok || f.Severity != finding.SevError || f.NextAction != finding.FixHere || f.Location != "workflow/protected-paths.yaml" {
			t.Fatalf("%s: want unknown-changes: %v", mode, r.Findings)
		}
		r, _ = Run(t.TempDir(), mode, []string{})
		if hasRule(r, "protect.unknown-changes") || hasRule(r, "protect.changed") {
			t.Fatalf("%s: empty non-nil list means no changes: %v", mode, r.Findings)
		}
	}
}

func TestUnknownModeIsError(t *testing.T) {
	useFakeGit(t)
	for _, m := range []string{"pre-commit", "CI", ""} {
		if _, err := Run(t.TempDir(), m, []string{}); err == nil {
			t.Errorf("mode %q: want error", m)
		}
	}
}

func TestInvalidBaseIsErrorWithoutGitCall(t *testing.T) {
	f := useFakeGit(t)
	for _, b := range []string{"--evil", "-x", "a b", "a;b", "a$b"} {
		if _, err := RunWithOptions(t.TempDir(), "ci", []string{}, Options{Base: b}); err == nil {
			t.Errorf("base %q: want error", b)
		}
	}
	if f.gitCalls() != 0 {
		t.Fatalf("no git call expected: %v", f.calls)
	}
	if _, err := RunWithOptions(t.TempDir(), "ci", []string{}, Options{Base: "release/1.0~2^"}); err != nil {
		t.Fatalf("valid base rejected: %v", err)
	}
}

func TestIgnoreGlobDoesNotHideApprovedDocs(t *testing.T) {
	useFakeGit(t)
	root := tempWithConfig(t, "ignore: [\"docs/**\"]\n")
	put(t, root, "docs/decisions/D-001.md", decisionDoc("D-001", "approved"))
	r := mustRun(t, root)
	if got := locs(r, "approval.invalid"); len(got) != 1 || got[0] != "docs/decisions/D-001.md" {
		t.Fatalf("ignored approved doc must still be checked: %v", r.Findings)
	}
	// an ignored unparsable file adds no doc.parse finding
	put(t, root, "docs/bad.md", "no front matter\n")
	if hasRule(mustRun(t, root), "doc.parse") {
		t.Fatal("ignored file must not be reported as unparsable")
	}
}

func TestLocalModeReadsAnchorsFromWorkingTree(t *testing.T) {
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", goodCommit))
	f := useFakeGit(t) // empty base: would fail closed if consulted
	r, err := Run(root, "local", nil)
	if err != nil {
		t.Fatal(err)
	}
	if hasRule(r, "approval.invalid") {
		t.Fatalf("local mode must use working-tree roles: %v", r.Findings)
	}
	for _, c := range f.calls {
		if c[0] == "ls-tree" || c[0] == "show" {
			t.Fatalf("local mode must not read the base: %v", f.calls)
		}
	}
}
