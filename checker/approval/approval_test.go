package approval

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type fakeGit struct {
	out string
	err error
}

func (f fakeGit) Run(dir string, args ...string) (string, error) { return f.out, f.err }

type recGit struct {
	out   string
	calls [][]string
}

func (r *recGit) Run(dir string, args ...string) (string, error) {
	r.calls = append(r.calls, append([]string{dir}, args...))
	return r.out, nil
}

func TestVerifyMatrix(t *testing.T) {
	roles := Roles{"tech-lead": {"SHA256:abc"}}
	cases := []struct {
		out  string
		err  error
		want Result
	}{
		{"G\nSHA256:abc\n", nil, OK},
		{"N\n\n", nil, Unsigned},
		{"B\nSHA256:abc\n", nil, BadSignature},
		{"R\nSHA256:abc\n", nil, BadSignature},
		{"E\nSHA256:abc\n", nil, BadSignature},
		{"X\nSHA256:abc\n", nil, ExpiredKey},
		{"Y\nSHA256:abc\n", nil, ExpiredKey},
		{"G\nSHA256:zzz\n", nil, KeyNotInRole},
		{"G\n\n", nil, KeyNotInRole},
		{"G\nSHA256:ABC\n", nil, KeyNotInRole},
		{"U\nSHA256:abc\n", nil, OK},
		{"U\nSHA256:zzz\n", nil, KeyNotInRole},
		{"Z\nSHA256:abc\n", nil, BadSignature},
		{"", nil, BadSignature},
		{"G\r\nSHA256:abc\r\n", nil, OK},
		{"", errors.New("bad object"), CommitMissing},
	}
	for _, c := range cases {
		if got := Verify(fakeGit{c.out, c.err}, ".", "deadbeef", "tech-lead", roles); got != c.want {
			t.Errorf("%q: got %s want %s", c.out, got, c.want)
		}
	}
}

func TestUnknownRoleIsKeyNotInRole(t *testing.T) {
	roles := Roles{"tech-lead": {"SHA256:abc"}}
	if got := Verify(fakeGit{"G\nSHA256:abc\n", nil}, ".", "deadbeef", "nobody", roles); got != KeyNotInRole {
		t.Errorf("got %s", got)
	}
}

func TestVerifyArgv(t *testing.T) {
	r := &recGit{out: "N\n\n"}
	Verify(r, "/repo", "deadbeef", "x", Roles{})
	want := []string{"/repo", "log", "-1", "--format=%G?%n%GF", "deadbeef"}
	if len(r.calls) != 1 || strings.Join(r.calls[0], "|") != strings.Join(want, "|") {
		t.Errorf("calls = %v", r.calls)
	}
}

func TestInvalidCommitNoGitCall(t *testing.T) {
	for _, c := range []string{"--output=x", "", "zzzz", "abc", "deadbeef\n"} {
		r := &recGit{out: "G\nSHA256:abc\n"}
		got := Verify(r, ".", c, "tech-lead", Roles{"tech-lead": {"SHA256:abc"}})
		if got != CommitMissing || len(r.calls) != 0 {
			t.Errorf("%q: got %s, calls %d", c, got, len(r.calls))
		}
	}
}

func TestLoadRoles(t *testing.T) {
	dir := t.TempDir()
	r, err := LoadRoles(filepath.Join(dir, "missing.yaml"))
	if err != nil || len(r) != 0 || r == nil {
		t.Errorf("missing: %v %v", r, err)
	}
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	r, err = LoadRoles(write("ok.yaml", "roles:\n  tech-lead: [\"SHA256:abc\"]\n  product-owner:\n    - SHA256:def\n"))
	if err != nil || len(r["tech-lead"]) != 1 || r["product-owner"][0] != "SHA256:def" {
		t.Errorf("valid: %v %v", r, err)
	}
	if _, err = LoadRoles(write("bad.yaml", "roles: [unclosed")); err == nil {
		t.Error("malformed: want error")
	}
	if _, err = LoadRoles(write("shape.yaml", "roles:\n  tech-lead: notalist\n")); err == nil {
		t.Error("wrong shape: want error")
	}
	if _, err = LoadRoles(write("shape2.yaml", "roles: [a, b]\n")); err == nil {
		t.Error("roles as list: want error")
	}
}

func gitEnv(dir string) []string {
	empty := filepath.Join(dir, "gitconfig-empty")
	_ = os.WriteFile(empty, nil, 0o644)
	return append(os.Environ(), "GIT_CONFIG_GLOBAL="+empty, "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
}

func TestExecGitIntegration(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	repo := t.TempDir()
	cfg := t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = gitEnv(cfg)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-q")
	run("-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false",
		"commit", "-q", "--allow-empty", "-m", "init")
	sha := run("rev-parse", "HEAD")

	// Make ExecGit hermetic too: it inherits the process environment.
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(cfg, "gitconfig-empty"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	roles := Roles{"tech-lead": {"SHA256:abc"}}
	if got := Verify(ExecGit{}, repo, sha, "tech-lead", roles); got != Unsigned {
		t.Errorf("unsigned commit: got %s", got)
	}
	if got := Verify(ExecGit{}, repo, strings.Repeat("a", 40), "tech-lead", roles); got != CommitMissing {
		t.Errorf("missing commit: got %s", got)
	}
}

func TestParseRoles(t *testing.T) {
	r, err := ParseRoles([]byte("roles:\n  a: [\"SHA256:x\"]\n"))
	if err != nil || r["a"][0] != "SHA256:x" {
		t.Fatalf("valid: %v %v", r, err)
	}
	if r, err = ParseRoles(nil); err != nil || r == nil || len(r) != 0 {
		t.Fatalf("empty: %v %v", r, err)
	}
	if _, err = ParseRoles([]byte("roles: [unclosed")); err == nil {
		t.Fatal("malformed: want error")
	}
}
