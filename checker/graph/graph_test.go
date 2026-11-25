package graph

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"workflowkit/checker/doc"
	"workflowkit/checker/finding"
)

func mkAt(path, id string) doc.Doc {
	return doc.Doc{Path: path, Fields: map[string]any{"id": id}}
}

func mk(id, status string, dependsOn ...string) doc.Doc {
	d := mkAt("docs/"+id+".md", id)
	if status != "" {
		d.Fields["status"] = status
	}
	if dependsOn != nil {
		l := make([]any, len(dependsOn))
		for i, s := range dependsOn {
			l[i] = s
		}
		d.Fields["depends_on"] = l
	}
	return d
}

func countRule(fs []finding.Finding, rule string) int {
	n := 0
	for _, f := range fs {
		if f.RuleID == rule {
			n++
		}
	}
	return n
}

func TestDuplicateIDAcrossDirectories(t *testing.T) {
	g, f := Build([]doc.Doc{mkAt("docs/b/D-001.md", "D-001"), mkAt("docs/a/D-001.md", "D-001")})
	if len(f) != 1 || f[0].RuleID != "graph.duplicate-id" {
		t.Fatal(f)
	}
	if f[0].Location != "docs/a/D-001.md" || !strings.Contains(f[0].Message, "docs/b/D-001.md") || !strings.Contains(f[0].Message, "D-001") {
		t.Fatal(f[0])
	}
	if d, _ := g.Get("D-001"); d.Path != "docs/a/D-001.md" {
		t.Fatal(d.Path)
	}
}

func TestSelfDependencyAndCycle(t *testing.T) {
	_, f := Build([]doc.Doc{mk("D-001", "approved", "D-001"), mk("D-002", "approved", "D-003"), mk("D-003", "approved", "D-002")})
	if countRule(f, "graph.cycle") != 2 {
		t.Fatalf("%v", f)
	}
	for _, x := range f {
		if x.Location == "docs/D-002.md" && !strings.Contains(x.Message, "D-002 -> D-003 -> D-002") {
			t.Fatal(x.Message)
		}
	}
}

func TestCycleReportedOnceAcrossFiles(t *testing.T) {
	d := []doc.Doc{mk("D-003", "approved", "D-001"), mk("D-001", "approved", "D-002"), mk("D-002", "approved", "D-003")}
	_, f := Build(d)
	if len(f) != 1 || f[0].Location != "docs/D-001.md" || !strings.Contains(f[0].Message, "D-001 -> D-002 -> D-003 -> D-001") {
		t.Fatalf("%v", f)
	}
}

func TestDanglingReference(t *testing.T) {
	_, f := Build([]doc.Doc{mk("D-001", "approved", "D-404")})
	if len(f) != 1 || f[0].RuleID != "graph.dangling-ref" || !strings.Contains(f[0].Message, "D-404") || !strings.Contains(f[0].Message, "depends_on") {
		t.Fatal(f)
	}
}

func TestDanglingSingleValuedFields(t *testing.T) {
	d := mk("D-001", "approved")
	d.Fields["vision"] = "V-9"
	d.Fields["target"] = ""
	_, f := Build([]doc.Doc{d})
	if len(f) != 1 || !strings.Contains(f[0].Message, "vision") {
		t.Fatal(f)
	}
}

func TestNeedsReviewCascade(t *testing.T) {
	g, _ := Build([]doc.Doc{mk("D-001", "superseded"), mk("D-002", "approved", "D-001"), mk("D-003", "approved")})
	if !reflect.DeepEqual(g.NeedsReview(), []string{"D-002"}) {
		t.Fatal(g.NeedsReview())
	}
}

func TestSupersededChainOnlyFirstFlagged(t *testing.T) {
	g, f := Build([]doc.Doc{mk("D-001", "approved"), mk("D-002", "superseded", "D-001"), mk("D-003", "approved", "D-002")})
	if !reflect.DeepEqual(g.NeedsReview(), []string{"D-003"}) {
		t.Fatal(g.NeedsReview())
	}
	if len(f) != 1 || f[0].RuleID != "graph.superseded-dependency" || f[0].Location != "docs/D-003.md" {
		t.Fatal(f)
	}
}

func TestEmptyInput(t *testing.T) {
	g, f := Build(nil)
	if len(f) != 0 || g == nil || g.NeedsReview() == nil || len(g.NeedsReview()) != 0 {
		t.Fatal(f)
	}
	if _, ok := g.Get("x"); ok {
		t.Fatal("unexpected")
	}
}

func TestSkipsEmptyIDAndDoesNotMutateInput(t *testing.T) {
	in := []doc.Doc{mk("D-002", "approved"), mkAt("docs/x.md", ""), mk("D-001", "approved")}
	_, f := Build(in)
	if len(f) != 0 || in[0].Path != "docs/D-002.md" || in[2].Path != "docs/D-001.md" {
		t.Fatal(f, in)
	}
}

func TestLongChain(t *testing.T) {
	var d []doc.Doc
	for i := 0; i < 1000; i++ {
		if i == 0 {
			d = append(d, mk("D-000", "approved"))
		} else {
			d = append(d, mk(fmt.Sprintf("D-%03d", i), "approved", fmt.Sprintf("D-%03d", i-1)))
		}
	}
	if _, f := Build(d); len(f) != 0 {
		t.Fatal(f[0])
	}
}

func TestDocsSortedByPathAndCopied(t *testing.T) {
	g, _ := Build([]doc.Doc{mk("D-002", "approved"), mkAt("docs/x.md", ""), mk("D-001", "approved")})
	got := g.Docs()
	if len(got) != 2 || got[0].Path != "docs/D-001.md" || got[1].Path != "docs/D-002.md" {
		t.Fatal(got)
	}
	got[0].Path = "changed"
	if g.Docs()[0].Path != "docs/D-001.md" {
		t.Fatal("Docs must return a copy")
	}
	empty, _ := Build(nil)
	if len(empty.Docs()) != 0 {
		t.Fatal("expected no docs")
	}
}
