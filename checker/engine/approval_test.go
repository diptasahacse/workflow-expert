package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"workflowkit/checker/approval"
	"workflowkit/checker/finding"
	"workflowkit/checker/protect"
)

const (
	goodCommit = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	badCommit  = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	fpr        = "SHA256:leadkey"
)

// fakeGit answers `git log -1 --format=%G?%n%GF <commit>`: a good signature by
// fpr for goodCommit, and "N" (unsigned) for any other commit.
type fakeGit struct{}

func (fakeGit) Run(dir string, args ...string) (string, error) {
	if args[len(args)-1] == goodCommit {
		return "G\n" + fpr + "\n", nil
	}
	return "N\n\n", nil
}

func useFakeGit(t *testing.T) {
	t.Helper()
	old := NewGit
	NewGit = func() approval.GitRunner { return fakeGit{} }
	t.Cleanup(func() { NewGit = old })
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
	useFakeGit(t)
	r := mustRun(t, approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", goodCommit)))
	if hasRule(r, "approval.invalid") {
		t.Fatalf("unexpected: %v", r.Findings)
	}
}

func TestUnsignedRecordStillFails(t *testing.T) {
	useFakeGit(t)
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", badCommit))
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
	useFakeGit(t)
	r := mustRun(t, approvedProject(t, recordDoc("AP-001", "D-001", "ghost-role", goodCommit)))
	f, ok := find(r, "approval.invalid")
	if !ok || !strings.Contains(f.Message, "key_not_in_role") {
		t.Fatalf("want key_not_in_role: %v", r.Findings)
	}
}

func TestRecordForOtherTargetDoesNotCount(t *testing.T) {
	useFakeGit(t)
	r := mustRun(t, approvedProject(t, recordDoc("AP-001", "D-999", "tech-lead", goodCommit)))
	f, ok := find(r, "approval.invalid")
	if !ok || !strings.Contains(f.Message, "no approval record") {
		t.Fatalf("want no-record finding: %v", r.Findings)
	}
}

func TestMissingRolesFileFailsClosed(t *testing.T) {
	useFakeGit(t)
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", goodCommit))
	if err := os.Remove(filepath.Join(root, "workflow", "roles.yaml")); err != nil {
		t.Fatal(err)
	}
	if !hasRule(mustRun(t, root), "approval.invalid") {
		t.Fatal("approved doc must fail without roles file")
	}
}

func TestMalformedRolesFileIsCheckerError(t *testing.T) {
	useFakeGit(t)
	root := approvedProject(t, "")
	put(t, root, "workflow/roles.yaml", "roles: [unclosed\n")
	if _, err := Run(root, "ci", nil); err == nil {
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
	useFakeGit(t)
	root := t.TempDir()
	put(t, root, "workflow/roles.yaml", rolesYAML)
	put(t, root, "docs/approvals/AP-001.md", recordDoc("AP-001", "workflow/roles.yaml", "tech-lead", goodCommit))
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

func TestPatternsFallBackToDefaultsAndHonorFile(t *testing.T) {
	useFakeGit(t)
	root := t.TempDir()
	r, _ := Run(root, "ci", []string{"schemas/x.json"})
	if !hasRule(r, "protect.changed") {
		t.Fatal("default patterns should protect schemas/**")
	}
	if len(protect.DefaultPatterns) != 7 {
		t.Fatal("defaults changed")
	}
	put(t, root, "workflow/protected-paths.yaml", "patterns: [only/**]\n")
	r, _ = Run(root, "ci", []string{"schemas/x.json", "only/a"})
	if got := locs(r, "protect.changed"); len(got) != 1 || got[0] != "only/a" {
		t.Fatalf("custom patterns: %v", r.Findings)
	}
	put(t, root, "workflow/protected-paths.yaml", "patterns: nope\n")
	if _, err := Run(root, "ci", nil); err == nil {
		t.Fatal("malformed patterns must be a checker error")
	}
}

func TestApprovalAndProtectRulesAreCore(t *testing.T) {
	useFakeGit(t)
	root := tempWithConfig(t, "disable: [approval.valid]\nseverity:\n  protect.paths: warn\n")
	put(t, root, "docs/decisions/D-001.md", decisionDoc("D-001", "approved"))
	r, err := Run(root, "ci", []string{"rules/x.yaml"})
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
