package engine

import "testing"

func TestApprovedIDsVerifiedRecord(t *testing.T) {
	useFakeGit(t)
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", goodCommit))
	ids, err := ApprovedIDs(root)
	if err != nil {
		t.Fatal(err)
	}
	if !ids["D-001"] || len(ids) != 1 {
		t.Fatalf("ids = %v", ids)
	}
	if ids["D-002"] { // nil-safe lookups of absent ids
		t.Fatal("unexpected id")
	}
}

func TestApprovedIDsUnsignedAbsent(t *testing.T) {
	useFakeGit(t)
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", badCommit))
	ids, err := ApprovedIDs(root)
	if err != nil {
		t.Fatal(err)
	}
	if ids["D-001"] {
		t.Fatalf("unsigned record must not approve: %v", ids)
	}
}

func TestApprovedIDsWrongKeyAbsent(t *testing.T) {
	useFakeGit(t)
	root := approvedProject(t, recordDoc("AP-001", "D-001", "tech-lead", attackCommit))
	ids, _ := ApprovedIDs(root)
	if ids["D-001"] {
		t.Fatal("record signed by a non-role key must not approve")
	}
}

func TestApprovedIDsMissingRolesIsEmpty(t *testing.T) {
	useFakeGit(t)
	root := t.TempDir()
	put(t, root, "docs/approvals/AP-001.md", recordDoc("AP-001", "D-001", "tech-lead", goodCommit))
	ids, err := ApprovedIDs(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("ids = %v", ids)
	}
}

func TestApprovedIDsBadRolesIsError(t *testing.T) {
	useFakeGit(t)
	root := t.TempDir()
	put(t, root, "workflow/roles.yaml", "roles: [unclosed")
	if _, err := ApprovedIDs(root); err == nil {
		t.Fatal("want error")
	}
}

func TestLoadGraphHonorsIgnore(t *testing.T) {
	root := t.TempDir()
	put(t, root, "docs/decisions/D-001.md", decisionDoc("D-001", "draft"))
	put(t, root, "docs/skip/D-002.md", decisionDoc("D-002", "draft"))
	g, err := LoadGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Docs()) != 2 {
		t.Fatalf("docs = %d, want 2", len(g.Docs()))
	}
	put(t, root, "workflow/config.yaml", "ignore: [docs/skip/**]\n")
	g, err = LoadGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Docs()) != 1 {
		t.Fatalf("docs = %d, want 1 after ignore", len(g.Docs()))
	}
}

func TestLoadGraphEmptyAndBadConfig(t *testing.T) {
	root := t.TempDir()
	if g, err := LoadGraph(root); err != nil || len(g.Docs()) != 0 {
		t.Fatalf("empty: %v", err)
	}
	put(t, root, "workflow/config.yaml", "ignore: [unclosed")
	if _, err := LoadGraph(root); err == nil {
		t.Fatal("want config error")
	}
}

func TestValidBase(t *testing.T) {
	for b, want := range map[string]bool{"origin/main": true, "release/1": true, "HEAD~2": true, "--evil": false, "": false, "a b": false} {
		if ValidBase(b) != want {
			t.Errorf("ValidBase(%q) = %v", b, !want)
		}
	}
}
