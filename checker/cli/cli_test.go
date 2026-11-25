package cli

import (
	"bytes"
	"strings"
	"testing"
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
