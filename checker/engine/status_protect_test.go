package engine

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const visionPath = "docs/shop/vision/vision.md"

func visionDoc(status, body string) string {
	return "---\nschema: vision@1\nid: V-001\ntitle: T\nstatus: " + status + "\n---\n\n" + body + "\n"
}

// statusProject has an approved-at-base vision whose working copy is edited.
func statusProject(t *testing.T, baseStatus string) (string, *fakeGit) {
	t.Helper()
	root := t.TempDir()
	put(t, root, "workflow/roles.yaml", rolesYAML)
	put(t, root, visionPath, visionDoc(baseStatus, "Edited body"))
	f := newFake()
	f.base = map[string]string{"workflow/roles.yaml": rolesYAML, visionPath: visionDoc(baseStatus, "Original body")}
	installFake(t, f)
	return root, f
}

func protectRun(t *testing.T, root string, changed ...string) []string {
	t.Helper()
	r, err := RunWithOptions(root, "ci", changed, Options{Base: "origin/main"})
	if err != nil {
		t.Fatal(err)
	}
	return locs(r, "protect.changed")
}

func TestApprovedDocEditedWithoutRecordIsProtected(t *testing.T) { // (a)
	root, _ := statusProject(t, "approved")
	r, err := RunWithOptions(root, "ci", []string{visionPath}, Options{Base: "origin/main"})
	if err != nil {
		t.Fatal(err)
	}
	f, ok := find(r, "protect.changed")
	if !ok || f.Location != visionPath || !strings.Contains(f.Message, `status "approved" at base`) {
		t.Fatalf("want status-based protect.changed: %v", r.Findings)
	}
}

func TestApprovedDocEditedWithVerifiedRecordPasses(t *testing.T) { // (b)
	root, _ := statusProject(t, "approved")
	put(t, root, "docs/approvals/AP-001.md", recordDoc("AP-001", "V-001", "tech-lead", goodCommit))
	if got := protectRun(t, root, visionPath, "docs/approvals/AP-001.md"); len(got) != 0 {
		t.Fatalf("verified record must unlock: %v", got)
	}
}

func TestProposedOrDraftBaseDocIsFree(t *testing.T) { // (c)
	for _, st := range []string{"proposed", "draft"} {
		root, _ := statusProject(t, st)
		if got := protectRun(t, root, visionPath); len(got) != 0 {
			t.Fatalf("%s: %v", st, got)
		}
	}
}

func TestNewProposedDecisionIsFree(t *testing.T) { // (d)
	root, _ := statusProject(t, "approved")
	put(t, root, "docs/decisions/D-009.md", decisionDoc("D-009", "proposed"))
	if got := protectRun(t, root, "docs/decisions/D-009.md"); len(got) != 0 {
		t.Fatalf("new file must not be protected: %v", got)
	}
}

func TestUnparsableOrUnreadableBaseIsProtected(t *testing.T) { // (e)
	root, f := statusProject(t, "approved")
	f.base[visionPath] = "no front matter here\n"
	got := protectRun(t, root, visionPath)
	if len(got) != 1 {
		t.Fatalf("unparsable base must be protected: %v", got)
	}
	f.base[visionPath] = visionDoc("draft", "x")
	delete(f.base, "workflow/roles.yaml")
	f.showErr = errors.New("boom")
	if got := protectRun(t, root, visionPath); len(got) != 1 {
		t.Fatalf("unreadable base must be protected: %v", got)
	}
}

func TestDeletedApprovedDocIsProtected(t *testing.T) { // (f)
	root, _ := statusProject(t, "approved")
	removeFile(t, root, visionPath)
	if got := protectRun(t, root, visionPath); len(got) != 1 || got[0] != visionPath {
		t.Fatalf("deleted approved doc must be protected: %v", got)
	}
}

func TestSupersededBaseDocIsProtected(t *testing.T) { // (g)
	root, _ := statusProject(t, "superseded")
	if got := protectRun(t, root, visionPath); len(got) != 1 {
		t.Fatalf("superseded doc must be protected: %v", got)
	}
}

func TestBaseDocReadArgv(t *testing.T) { // (h)
	root, f := statusProject(t, "approved")
	protectRun(t, root, visionPath, "src/main.go")
	var seq []string
	for _, c := range f.calls {
		j := strings.Join(c, " ")
		if strings.Contains(j, visionPath) {
			seq = append(seq, j)
		}
		if strings.Contains(j, "src/main.go") {
			t.Fatalf("non-document paths must not be read at base: %v", f.calls)
		}
	}
	want := []string{"ls-tree -r --name-only origin/main -- " + visionPath, "show origin/main:" + visionPath}
	if strings.Join(seq, "|") != strings.Join(want, "|") {
		t.Fatalf("want %v got %v", want, seq)
	}
}

func TestPatternMatchMessageNamesPattern(t *testing.T) {
	root, _ := statusProject(t, "approved")
	r, _ := RunWithOptions(root, "ci", []string{"workflow/roles.yaml"}, Options{Base: "origin/main"})
	f, ok := find(r, "protect.changed")
	if !ok || !strings.Contains(f.Message, `pattern "workflow/**"`) {
		t.Fatalf("want pattern message: %v", r.Findings)
	}
}

func TestNilChangedStillUnknown(t *testing.T) { // (i)
	root, _ := statusProject(t, "approved")
	r, err := RunWithOptions(root, "ci", nil, Options{Base: "origin/main"})
	if err != nil || !hasRule(r, "protect.unknown-changes") {
		t.Fatalf("want protect.unknown-changes: %v %v", r.Findings, err)
	}
}

func TestScanDirsIncludeWorkflowRoles(t *testing.T) {
	useFakeGit(t)
	root := t.TempDir()
	put(t, root, "workflow/roles/x.md", "no front matter\n")
	r := mustRun(t, root)
	if got := locs(r, "doc.parse"); len(got) != 1 || got[0] != "workflow/roles/x.md" {
		t.Fatalf("workflow/roles must be scanned: %v", r.Findings)
	}
}

func removeFile(t *testing.T, root, rel string) {
	t.Helper()
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
		t.Fatal(err)
	}
}
