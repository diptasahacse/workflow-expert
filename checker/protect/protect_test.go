package protect

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMatchesIgnoresSlashStyleCaseAndRejectsTraversal(t *testing.T) {
	for _, p := range []string{`WORKFLOW\Checker\x.go`, "workflow/checker/x.go", "workflow/checker/../checker/x.go", "workflow/../workflow/checker/x.go", `workflow\..\x`} {
		if !Matches(p, "workflow/checker/**") {
			t.Errorf("%q should be protected", p)
		}
	}
	if Matches("docs/readme.md", "workflow/checker/**") {
		t.Fatal("false positive")
	}
	for _, p := range []string{"/etc/passwd", `C:\x\y.md`, "c:/x", `\server\share\f`} {
		if !Matches(p, "workflow/checker/**") {
			t.Errorf("absolute %q should be protected", p)
		}
	}
	if Matches("docs/a..b/x.md", "workflow/checker/**") {
		t.Fatal("a name merely containing dots is not traversal")
	}
}

func TestLoadPatterns(t *testing.T) {
	root := t.TempDir()
	got, err := LoadPatterns(root)
	if err != nil || !reflect.DeepEqual(got, DefaultPatterns) {
		t.Fatalf("missing file: %v %v", got, err)
	}
	if !reflect.DeepEqual(DefaultPatterns, []string{"workflow/**"}) {
		t.Fatalf("defaults must be exactly workflow/**, got %v", DefaultPatterns)
	}
	write := func(s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, "workflow"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "workflow", "protected-paths.yaml"), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("patterns: [a/**, b.md]\n")
	got, err = LoadPatterns(root)
	if err != nil || !reflect.DeepEqual(got, append(append([]string(nil), DefaultPatterns...), "a/**", "b.md")) {
		t.Fatalf("custom: %v %v", got, err)
	}
	for _, bad := range []string{"patterns: [unclosed\n", "patterns: notalist\n", "- a\n- b\n"} {
		write(bad)
		if _, err := LoadPatterns(root); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestKitProtectedPathsFileCoversKit(t *testing.T) {
	got, err := LoadPatterns(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, p := range got {
		have[p] = true
	}
	for _, want := range []string{"workflow/**", "rules/**", "schemas/**", "checker/**", "cmd/**", "kit.go", "go.mod", "go.sum",
		"stages/**", "roles/**", "skills/**", "templates/**", ".github/**"} {
		if !have[want] {
			t.Errorf("kit protected paths miss %q: %v", want, got)
		}
	}
}

func TestParsePatternsUnionsWithDefaults(t *testing.T) {
	got, err := ParsePatterns([]byte("patterns: [only/**, WORKFLOW/**]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(DefaultPatterns)+1 || got[len(got)-1] != "only/**" {
		t.Fatalf("want defaults plus only/**: %v", got)
	}
	for _, d := range DefaultPatterns {
		found := false
		for _, g := range got {
			found = found || g == d
		}
		if !found {
			t.Errorf("default %q dropped", d)
		}
	}
	// a file that lists nothing (or something else) cannot remove protection
	for _, s := range []string{"", "patterns: []\n", "patterns: [x]\n"} {
		got, err = ParsePatterns([]byte(s))
		if err != nil || !Matches("workflow/roles.yaml", firstMatching(got, "workflow/roles.yaml")) {
			t.Errorf("%q: %v %v", s, got, err)
		}
	}
	if _, err = ParsePatterns([]byte("patterns: nope\n")); err == nil {
		t.Fatal("wrong shape: want error")
	}
}

func firstMatching(pats []string, p string) string {
	for _, x := range pats {
		if Matches(p, x) {
			return x
		}
	}
	return "\x00never"
}
