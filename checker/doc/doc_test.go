package doc

import (
	"errors"
	"os"
	"reflect"
	"testing"
)

func mustRead(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCRLFAndBOMParseLikeUnix(t *testing.T) {
	u, _ := Parse("a.md", mustRead(t, "testdata/unix.md"))
	w, err := Parse("a.md", mustRead(t, "testdata/crlf_bom.md"))
	if err != nil {
		t.Fatal(err)
	}
	if u.String("id") == "" || w.String("id") != u.String("id") || w.String("title") != u.String("title") {
		t.Fatal("differs")
	}
	if !reflect.DeepEqual(w.Strings("tags"), []string{"a", "b"}) {
		t.Fatalf("tags %v", w.Strings("tags"))
	}
}

func TestBengaliTitleSurvives(t *testing.T) {
	d, _ := Parse("b.md", mustRead(t, "testdata/bengali.md"))
	if d.String("title") != "ভিশন যাচাই" {
		t.Fatalf("got %q", d.String("title"))
	}
}

func TestUnclosedFrontMatter(t *testing.T) {
	_, err := Parse("c.md", mustRead(t, "testdata/unclosed.md"))
	if !errors.Is(err, ErrUnclosedFrontMatter) {
		t.Fatal(err)
	}
}

func TestNoFrontMatter(t *testing.T) {
	_, err := Parse("n.md", mustRead(t, "testdata/nofm.md"))
	if !errors.Is(err, ErrNoFrontMatter) {
		t.Fatal(err)
	}
}

func TestBadYAML(t *testing.T) {
	_, err := Parse("y.md", []byte("---\na: [1, 2\n---\nx\n"))
	if !errors.Is(err, ErrBadYAML) {
		t.Fatal(err)
	}
}

func TestEmptyFrontMatterAndTrailingSpaces(t *testing.T) {
	d, err := Parse("e.md", []byte("---\n---\nbody\n"))
	if err != nil || len(d.Fields) != 0 || d.Body != "body\n" {
		t.Fatalf("%v %v %q", err, d.Fields, d.Body)
	}
	d, err = Parse("e.md", []byte("--- \t\nid: 5\n---\t \nbody"))
	if err != nil || d.String("id") != "5" {
		t.Fatalf("%v %v", err, d.Fields)
	}
}

func TestAccessors(t *testing.T) {
	d := Doc{Fields: map[string]any{"n": nil, "l": []any{"x", 2}, "s": "v"}}
	if d.String("missing") != "" || d.String("n") != "" || d.String("s") != "v" {
		t.Fatal("String")
	}
	if d.Strings("s") != nil || d.Strings("missing") != nil {
		t.Fatal("Strings non-list")
	}
	if !reflect.DeepEqual(d.Strings("l"), []string{"x", "2"}) {
		t.Fatalf("%v", d.Strings("l"))
	}
}

func TestLoadDirsSkipsIndexAndReportsBadFiles(t *testing.T) {
	docs, fs := LoadDirs("testdata/tree", []string{"docs", "nope"})
	if len(docs) != 1 || len(fs) != 1 || fs[0].RuleID != "doc.parse" {
		t.Fatalf("%d docs %v", len(docs), fs)
	}
	if docs[0].Path != "docs/good.md" || fs[0].Location != "docs/bad.md" {
		t.Fatalf("%q %q", docs[0].Path, fs[0].Location)
	}
}

func TestDatesAndFloatsKeepSourceForm(t *testing.T) {
	src := "---\nreview_by: 2027-03-01\nquoted: \"2027-03-01\"\nver: 1.10\nn: 3\nstamp: 2027-03-01T10:30:00Z\nm:\n  d: 2027-03-02\nl:\n  - 2027-03-03\n---\n"
	d, err := Parse("d.md", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{"review_by": "2027-03-01", "quoted": "2027-03-01", "ver": "1.10", "n": "3", "stamp": "2027-03-01T10:30:00Z"} {
		if got, ok := d.Fields[k].(string); k != "n" && (!ok || got != want) {
			t.Fatalf("%s: %#v", k, d.Fields[k])
		}
		if d.String(k) != want {
			t.Fatalf("%s: String=%q", k, d.String(k))
		}
	}
	if v, ok := d.Fields["m"].(map[string]any)["d"].(string); !ok || v != "2027-03-02" {
		t.Fatalf("nested map: %#v", d.Fields["m"])
	}
	if v, ok := d.Fields["l"].([]any)[0].(string); !ok || v != "2027-03-03" {
		t.Fatalf("list: %#v", d.Fields["l"])
	}
}
