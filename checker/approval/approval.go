// Package approval verifies that a commit carries a valid signature from a key
// listed for a role in the roles file (the repository's root of trust).
package approval

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Roles maps a role name to the signing-key fingerprints allowed to act as it.
type Roles map[string][]string

// LoadRoles reads a roles file. A missing file yields empty Roles and no error.
func LoadRoles(path string) (Roles, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Roles{}, nil
		}
		return nil, err
	}
	r, err := ParseRoles(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return r, nil
}

// ParseRoles parses the bytes of a roles file. Empty data yields empty Roles.
func ParseRoles(data []byte) (Roles, error) {
	var f struct {
		Roles map[string][]string `yaml:"roles"`
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	r := Roles(f.Roles)
	if r == nil {
		r = Roles{}
	}
	return r, nil
}

// GitRunner runs git in dir and returns its stdout.
type GitRunner interface {
	Run(dir string, args ...string) (string, error)
}

// ExecGit runs the real git binary without a shell.
type ExecGit struct{}

// Run implements GitRunner.
func (ExecGit) Run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_PAGER=cat", "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// Result is the outcome of verifying an approval.
type Result string

const (
	OK            Result = "ok"
	Unsigned      Result = "unsigned"
	BadSignature  Result = "bad_signature"
	ExpiredKey    Result = "expired_key"
	KeyNotInRole  Result = "key_not_in_role"
	CommitMissing Result = "commit_missing"
)

var commitRe = regexp.MustCompile(`^[0-9a-fA-F]{7,64}$`)

// Verify checks that commit is signed by a key listed under role in roles.
// Anything unrecognized fails closed.
func Verify(g GitRunner, repoDir, commit, role string, roles Roles) Result {
	if !commitRe.MatchString(commit) {
		return CommitMissing
	}
	out, err := g.Run(repoDir, "log", "-1", "--format=%G?%n%GF", commit)
	if err != nil {
		return CommitMissing
	}
	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	status := strings.TrimSpace(lines[0])
	fpr := ""
	if len(lines) > 1 {
		fpr = strings.TrimSpace(lines[1])
	}
	switch status {
	case "N":
		return Unsigned
	case "G", "U":
		if fpr != "" {
			for _, k := range roles[role] {
				if k == fpr {
					return OK
				}
			}
		}
		return KeyNotInRole
	case "X", "Y":
		return ExpiredKey
	default: // B, R, E, and anything unrecognized
		return BadSignature
	}
}
