package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"workflowkit/checker/approval"
	"workflowkit/checker/engine"
)

const (
	scenarioCommit = "0123456789abcdef0123456789abcdef01234567"
	visionRel      = "docs/shop/orders/vision/vision.md"
	openItemsRel   = "docs/shop/orders/vision/open-items.md"
	approvalRel    = "docs/shop/orders/vision/approval.md"
)

// repoRoot finds the repository root from this test file's location.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above " + file)
		}
		dir = parent
	}
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// scenarioGit answers only the single signature lookup the scenario needs.
type scenarioGit struct{ t *testing.T }

func (g scenarioGit) Run(dir string, args ...string) (string, error) {
	g.t.Helper()
	if strings.Join(args, " ") == "log -1 --format=%G?%n%GF "+scenarioCommit {
		return "G\nSHA256:tinyvision\n", nil
	}
	g.t.Errorf("unexpected git call: %v", args)
	return "", os.ErrInvalid
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func writeFile(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

func replaceOnce(t *testing.T, s, old, repl string) string {
	t.Helper()
	if strings.Count(s, old) != 1 {
		t.Fatalf("expected exactly one %q in fixture", old)
	}
	return strings.Replace(s, old, repl, 1)
}

func TestTinyVisionScenario(t *testing.T) {
	old := engine.NewGit
	engine.NewGit = func() approval.GitRunner { return scenarioGit{t} }
	t.Cleanup(func() { engine.NewGit = old })

	fixture := filepath.Join(repoRoot(t), "scenarios", "tiny-vision")
	dir := t.TempDir()
	copyTree(t, fixture, dir)
	vision := filepath.Join(dir, filepath.FromSlash(visionRel))
	items := filepath.Join(dir, filepath.FromSlash(openItemsRel))

	expect := func(n int) {
		t.Helper()
		for _, c := range []struct {
			cmd, file string
		}{{"status", "expected-status-%d.txt"}, {"next", "expected-next-%d.txt"}} {
			name := strings.Replace(c.file, "%d", string(rune('0'+n)), 1)
			want := readFile(t, filepath.Join(fixture, name))
			code, out, errs := run(c.cmd, "--root", dir)
			if code != 0 || errs != "" {
				t.Fatalf("state %d: wf %s exit %d stderr %q", n, c.cmd, code, errs)
			}
			if out != want {
				t.Fatalf("state %d: wf %s output\n got: %q\nwant: %q", n, c.cmd, out, want)
			}
		}
	}

	// State 1: draft with two open items.
	expect(1)
	if code, out, errs := run("check", "--root", dir, "--mode", "local"); code != ExitPass {
		t.Fatalf("state 1 check: %d %s %s", code, out, errs)
	}

	// State 2: open items resolved.
	v := readFile(t, vision)
	writeFile(t, vision, replaceOnce(t, v, "open_items: [q1, q2]", "open_items: []"))
	n := readFile(t, items)
	n = replaceOnce(t, n, "- [ ] q1", "- [x] q1")
	n = replaceOnce(t, n, "- [ ] q2", "- [x] q2")
	writeFile(t, items, n)
	expect(2)
	if code, out, errs := run("check", "--root", dir, "--mode", "local"); code != ExitPass {
		t.Fatalf("state 2 check: %d %s %s", code, out, errs)
	}

	// State 3: approved without an approval record -> the gate is blocked.
	v = readFile(t, vision)
	writeFile(t, vision, replaceOnce(t, v, "status: draft", "status: approved"))
	code, out, errs := run("check", "--root", dir, "--mode", "local", "--json")
	if code != ExitFail || errs != "" {
		t.Fatalf("state 3 check: %d %s %s", code, out, errs)
	}
	if !strings.Contains(out, `"approval.invalid"`) || !strings.Contains(out, visionRel) {
		t.Fatalf("state 3 check lacks approval.invalid at %s: %s", visionRel, out)
	}
	expect(3)

	// State 4: a verified approval record opens the gate.
	writeFile(t, filepath.Join(dir, filepath.FromSlash(approvalRel)), `---
schema: approval-record@1
id: AP-tiny
target: V-tiny
role: tech-lead
commit: "`+scenarioCommit+`"
date: 2026-01-01
---

Approval record for V-tiny (fixture only; no real signature).
`)
	code, out, errs = run("check", "--root", dir, "--mode", "local")
	if code != ExitPass || errs != "" {
		t.Fatalf("state 4 check: %d %s %s", code, out, errs)
	}
	expect(4)
}

func TestScenarioFilesAreNotScannedByKitCheck(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go not on PATH")
	}
	cmd := exec.Command("go", "run", "./cmd/wf", "check", "--root", ".", "--mode", "local")
	cmd.Dir = repoRoot(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("kit check failed with the scenario present: %v\n%s", err, out)
	}
}
