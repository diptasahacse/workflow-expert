package doc

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestAliasBombFailsFast(t *testing.T) {
	src := "---\nid: X\na: &a [x,x,x,x,x,x,x,x,x,x]\nb: &b [*a,*a,*a,*a,*a,*a,*a,*a,*a,*a]\nc: &c [*b,*b,*b,*b,*b,*b,*b,*b,*b,*b]\nd: &d [*c,*c,*c,*c,*c,*c,*c,*c,*c,*c]\ne: &e [*d,*d,*d,*d,*d,*d,*d,*d,*d,*d]\nf: &f [*e,*e,*e,*e,*e,*e,*e,*e,*e,*e]\ng: &g [*f,*f,*f,*f,*f,*f,*f,*f,*f,*f]\nh: &h [*g,*g,*g,*g,*g,*g,*g,*g,*g,*g]\ni: &i [*h,*h,*h,*h,*h,*h,*h,*h,*h,*h]\n---\n"
	start := time.Now()
	_, err := Parse("bomb.md", []byte(src))
	if !errors.Is(err, ErrBadYAML) {
		t.Fatalf("want ErrBadYAML, got %v", err)
	}
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Fatalf("took %v", d)
	}
}

func TestFewAliasesStillParse(t *testing.T) {
	src := "---\nid: X\nbase: &b [one, two]\ncopy: *b\nalso: *b\n---\nbody\n"
	d, err := Parse("a.md", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := d.Strings("also"); len(got) != 2 || got[1] != "two" {
		t.Fatalf("got %v", got)
	}
}

func TestOversizedFrontMatterRejected(t *testing.T) {
	src := "---\nid: X\nbig: \"" + strings.Repeat("a", 1<<20) + "\"\n---\n"
	if _, err := Parse("big.md", []byte(src)); err == nil || !strings.Contains(err.Error(), "front matter") {
		t.Fatalf("want size error, got %v", err)
	}
}

func TestDuplicateKeysRejected(t *testing.T) {
	cases := map[string]string{
		"status": "---\nid: X\nstatus: approved\nstatus: draft\n---\n",
		"id":     "---\nid: X\nid: Y\n---\n",
		"inner":  "---\nid: X\nmeta:\n  inner: 1\n  inner: 2\n---\n",
		"1":      "---\nid: X\n1: a\n\"1\": b\n---\n",
	}
	for key, src := range cases {
		_, err := Parse("d.md", []byte(src))
		if !errors.Is(err, ErrBadYAML) || !strings.Contains(err.Error(), "duplicate key \""+key+"\"") {
			t.Errorf("%s: want duplicate-key ErrBadYAML, got %v", key, err)
		}
	}
}

func TestMergeKeyIsLiteralNotDuplicate(t *testing.T) {
	src := "---\nid: X\nbase: &b {k: v}\nm:\n  <<: *b\n  own: 1\n---\n"
	d, err := Parse("m.md", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	m, _ := d.Fields["m"].(map[string]any)
	if _, ok := m["<<"]; !ok {
		t.Fatalf("merge key not kept literally: %v", m)
	}
}
