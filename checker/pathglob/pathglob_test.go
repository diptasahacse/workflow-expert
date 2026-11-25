package pathglob

import "testing"

func TestMatch(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"docs/superpowers/**", "docs/superpowers/specs/a.md", true},
		{"docs/superpowers/**", `DOCS\Superpowers\x.md`, true},
		{"docs/superpowers/**", "docs/superpowers", true},
		{"docs/superpowers/**", "docs/superpowersx/a.md", false},
		{"*.md", "a.md", true},
		{"*.md", "docs/a.md", false},
		{"**/x.md", "x.md", true},
		{"**/x.md", "a/b/x.md", true},
		{"**/x.md", "a/b/y.md", false},
		{"docs/?.md", "docs/a.md", true},
		{"docs/?.md", "docs/ab.md", false},
		{"./docs/*.md", "docs/a.md", true},
		{"docs/*.md", "./docs/a.md", true},
		{"a/**/b", "a/b", true},
		{"a/**/b", "a/x/y/b", true},
		{`docs\a\*.md`, "docs/a/z.md", true},
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.path); got != c.want {
			t.Errorf("Match(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}
