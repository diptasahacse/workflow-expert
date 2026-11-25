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
	if len(DefaultPatterns) != 7 {
		t.Fatalf("want 7 default patterns, got %d", len(DefaultPatterns))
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
	if err != nil || !reflect.DeepEqual(got, []string{"a/**", "b.md"}) {
		t.Fatalf("custom: %v %v", got, err)
	}
	for _, bad := range []string{"patterns: [unclosed\n", "patterns: notalist\n", "- a\n- b\n", "patterns: []\n", ""} {
		write(bad)
		if _, err := LoadPatterns(root); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestKitProtectedPathsFileMatchesDefaults(t *testing.T) {
	got, err := LoadPatterns(filepath.Join("..", ".."))
	if err != nil || !reflect.DeepEqual(got, DefaultPatterns) {
		t.Fatalf("kit file differs from defaults: %v %v", got, err)
	}
}
