package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"

	"bytes"
	"strings"
	"testing"
	"workflowkit/checker/approval"
	"workflowkit/checker/engine"
	"workflowkit/checker/state"
)

func TestUnknownCommandIsCheckerError(t *testing.T) {
	var out, errb bytes.Buffer
	code := Run([]string{"nope"}, &out, &errb)
	if code != ExitError {
		t.Fatalf("code = %d, want %d", code, ExitError)
	}
	if !strings.Contains(errb.String(), "unknown command") {
		t.Fatal("stderr missing message")
	}
}

func TestNoArgsIsCheckerError(t *testing.T) {
	var out, errb bytes.Buffer
	if Run(nil, &out, &errb) != ExitError {
		t.Fatal("want ExitError")
	}
	if !strings.Contains(errb.String(), "usage") {
		t.Fatal("stderr missing usage")
	}
}

func TestVersionPrintsVersionFile(t *testing.T) {
	var out, errb bytes.Buffer
	if Run([]string{"version"}, &out, &errb) != ExitPass {
		t.Fatal("non-zero")
	}
	if strings.TrimSpace(out.String()) != "0.0.1" {
		t.Fatalf("got %q", out.String())
	}
}

// fakeGit answers the engine's base-read calls (ls-tree: nothing at base) and
// records every call; diff calls return diffOut / diffErr.
type fakeGit struct {
	calls   [][]string
	diffOut string
	diffErr error
}

func (f *fakeGit) Run(_ string, args ...string) (string, error) {
	f.calls = append(f.calls, append([]string(nil), args...))
	if args[0] == "diff" {
		return f.diffOut, f.diffErr
	}
	return "", nil
}

func (f *fakeGit) diffCalls() [][]string {
	var out [][]string
	for _, c := range f.calls {
		if c[0] == "diff" {
			out = append(out, c)
		}
	}
	return out
}

func useGit(t *testing.T, f *fakeGit) *fakeGit {
	t.Helper()
	old := engine.NewGit
	engine.NewGit = func() approval.GitRunner { return f }
	t.Cleanup(func() { engine.NewGit = old })
	return f
}

func run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestCheckBadProjectFails(t *testing.T) {
	code, out, _ := run("check", "--root", "testdata/bad", "--json")
	if code != ExitFail || !strings.Contains(out, `"rule_id"`) {
		t.Fatalf("%d %s", code, out)
	}
}

func TestCheckGoodProjectPasses(t *testing.T) {
	code, out, errs := run("check", "--root", "testdata/good")
	if code != ExitPass {
		t.Fatalf("%d %s %s", code, out, errs)
	}
	if !strings.HasSuffix(out, "\n") {
		t.Fatalf("summary must end with a newline: %q", out)
	}
}

func TestCheckJSONIsValidWithFindingsArray(t *testing.T) {
	code, out, _ := run("check", "--root", "testdata/good", "--json")
	if code != ExitPass {
		t.Fatalf("code %d", code)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out)
	}
	if string(m["findings"]) != "[]" {
		t.Fatalf("findings = %s", m["findings"])
	}
}

func TestStatusAndNextOnEmptyProject(t *testing.T) {
	code, out, _ := run("status", "--root", "testdata/empty")
	if code != ExitPass || strings.TrimSpace(out) != "no visions" {
		t.Fatalf("%d %q", code, out)
	}
	code, out, _ = run("next", "--root", "testdata/empty")
	if code != ExitPass || strings.TrimSpace(out) != "kind=none doc=- roles=- reason=no visions" {
		t.Fatalf("%d %q", code, out)
	}
}

func TestStatusAndNextWithVision(t *testing.T) {
	useGit(t, &fakeGit{})
	root := t.TempDir()
	p := filepath.Join(root, "docs", "visions")
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	v := "---\nschema: vision@1\nid: V-1\ntitle: T\nstatus: draft\nsize: light\nopen_items: []\nparked_for_plan: []\ndecisions: []\n---\n\nBody\n"
	if err := os.WriteFile(filepath.Join(p, "V-1.md"), []byte(v), 0o644); err != nil {
		t.Fatal(err)
	}
	g, err := engine.LoadGraph(root)
	if err != nil {
		t.Fatal(err)
	}
	want := state.Derive(g, nil).Text()
	code, out, _ := run("status", "--root", root)
	if code != ExitPass || out != want+"\n" || !strings.HasPrefix(want, "V-1 draft size=light") {
		t.Fatalf("%d %q want %q", code, out, want)
	}
	code, out, _ = run("next", "--root", root)
	if code != ExitPass || !strings.HasPrefix(out, "kind=") || strings.Count(out, "\n") != 1 {
		t.Fatalf("%d %q", code, out)
	}
}

func TestCheckerErrorOnMissingRoot(t *testing.T) {
	for _, c := range []string{"check", "status", "next"} {
		code, out, errs := run(c, "--root", "testdata/nope")
		if code != ExitError || out != "" || errs == "" {
			t.Errorf("%s: %d %q %q", c, code, out, errs)
		}
	}
}

func TestBadInvocationsAreCheckerErrors(t *testing.T) {
	f := useGit(t, &fakeGit{})
	for _, args := range [][]string{
		{"check", "--bogus"},
		{"check", "extra"},
		{"status", "extra"},
		{"next", "--nope"},
		{"check", "--root", "testdata/good", "--mode", "weird"},
	} {
		code, out, errs := run(args...)
		if code != ExitError || out != "" || errs == "" {
			t.Errorf("%v: %d %q %q", args, code, out, errs)
		}
	}
	if len(f.calls) != 0 {
		t.Fatalf("git calls: %v", f.calls)
	}
}

func TestPrecommitArgv(t *testing.T) {
	f := useGit(t, &fakeGit{})
	code, out, errs := run("check", "--root", "testdata/good", "--mode", "precommit")
	if code != ExitPass {
		t.Fatalf("%d %s %s", code, out, errs)
	}
	want := [][]string{{"diff", "--cached", "--name-only", "-z"}}
	if !reflect.DeepEqual(f.diffCalls(), want) {
		t.Fatalf("diff calls = %v", f.diffCalls())
	}
}

func TestCIArgv(t *testing.T) {
	for _, tc := range []struct {
		args []string
		rev  string
	}{
		{nil, "origin/main...HEAD"},
		{[]string{"--base", "release/1"}, "release/1...HEAD"},
	} {
		f := useGit(t, &fakeGit{})
		args := append([]string{"check", "--root", "testdata/good", "--mode", "ci"}, tc.args...)
		if code, out, errs := run(args...); code != ExitPass {
			t.Fatalf("%v: %d %s %s", args, code, out, errs)
		}
		want := [][]string{{"diff", "--name-only", "-z", tc.rev}}
		if !reflect.DeepEqual(f.diffCalls(), want) {
			t.Fatalf("%v: diff calls = %v", args, f.diffCalls())
		}
	}
}

func TestGitFailureIsCheckerError(t *testing.T) {
	for _, mode := range []string{"precommit", "ci"} {
		useGit(t, &fakeGit{diffErr: errors.New("boom")})
		code, out, errs := run("check", "--root", "testdata/good", "--mode", mode)
		if code != ExitError || out != "" || !strings.Contains(errs, "boom") {
			t.Errorf("%s: %d %q %q", mode, code, out, errs)
		}
	}
}

func TestCIEmptyDiffIsNotUnknown(t *testing.T) {
	useGit(t, &fakeGit{})
	code, out, _ := run("check", "--root", "testdata/good", "--mode", "ci", "--json")
	if code != ExitPass || strings.Contains(out, "protect.unknown-changes") {
		t.Fatalf("%d %s", code, out)
	}
}

func TestInvalidBaseMakesNoGitCall(t *testing.T) {
	f := useGit(t, &fakeGit{})
	code, out, errs := run("check", "--root", "testdata/good", "--mode", "ci", "--base", "--evil")
	if code != ExitError || out != "" || errs == "" || len(f.calls) != 0 {
		t.Fatalf("%d %q %q calls=%v", code, out, errs, f.calls)
	}
}

func TestChangedPathsAreNormalizedBeforeProtectedCheck(t *testing.T) {
	useGit(t, &fakeGit{diffOut: `workflow\roles.yaml` + "\x00docs/কথা.md\x00\x00"})
	code, out, _ := run("check", "--root", "testdata/good", "--mode", "precommit", "--json")
	if code != ExitFail || !strings.Contains(out, "protect.changed") || !strings.Contains(out, "workflow/roles.yaml") || strings.Contains(out, `workflow\roles`) {
		t.Fatalf("%d %s", code, out)
	}
}

func TestParseNameList(t *testing.T) {
	got := parseNameList(`a\b.md` + "\x00docs/ডক/x.md\x00\x00")
	want := []string{"a/b.md", "docs/ডক/x.md"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	empty := parseNameList("")
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty must be non-nil and empty: %#v", empty)
	}
}
