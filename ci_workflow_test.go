package kit_test

import (
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type ciStep struct {
	Name            string `yaml:"name"`
	Uses            string `yaml:"uses"`
	Run             string `yaml:"run"`
	ContinueOnError bool   `yaml:"continue-on-error"`
}

type ciWorkflow struct {
	Name        string            `yaml:"name"`
	On          map[string]any    `yaml:"on"`
	Permissions map[string]string `yaml:"permissions"`
	Jobs        map[string]struct {
		Strategy struct {
			Matrix struct {
				OS []string `yaml:"os"`
			} `yaml:"matrix"`
		} `yaml:"strategy"`
		Steps []ciStep `yaml:"steps"`
	} `yaml:"jobs"`
}

func loadCI(t *testing.T) (ciWorkflow, string) {
	t.Helper()
	raw, err := os.ReadFile(".github/workflows/ci.yml")
	if err != nil {
		t.Fatalf("read workflow: %v", err)
	}
	var wf ciWorkflow
	if err := yaml.Unmarshal(raw, &wf); err != nil {
		t.Fatalf("parse workflow: %v", err)
	}
	return wf, string(raw)
}

func TestCIWorkflowStructure(t *testing.T) {
	wf, raw := loadCI(t)

	if wf.Name != "ci" {
		t.Errorf("workflow name = %q, want ci", wf.Name)
	}
	for _, trig := range []string{"push", "pull_request"} {
		if _, ok := wf.On[trig]; !ok {
			t.Errorf("missing trigger %q", trig)
		}
	}
	if wf.Permissions["contents"] != "read" {
		t.Errorf("permissions.contents = %q, want read", wf.Permissions["contents"])
	}
	if strings.Contains(raw, "secrets.") {
		t.Error("workflow must not reference secrets")
	}

	job, ok := wf.Jobs["ci"]
	if !ok {
		t.Fatal("missing job ci")
	}
	gotOS := append([]string(nil), job.Strategy.Matrix.OS...)
	sort.Strings(gotOS)
	wantOS := []string{"macos-latest", "ubuntu-latest", "windows-latest"}
	if !reflect.DeepEqual(gotOS, wantOS) {
		t.Errorf("matrix os = %v, want %v", gotOS, wantOS)
	}

	allowed := map[string]bool{
		"actions/checkout@v4":        true,
		"actions/setup-go@v5":        true,
		"actions/upload-artifact@v4": true,
	}
	var vet, test, build, local, ci *ciStep
	for i := range job.Steps {
		s := &job.Steps[i]
		if s.Uses != "" && !allowed[s.Uses] {
			t.Errorf("action %q is not on the allowed list", s.Uses)
		}
		switch {
		case strings.Contains(s.Run, "go vet"):
			vet = s
		case strings.Contains(s.Run, "go test"):
			test = s
		case strings.Contains(s.Run, "go build"):
			build = s
		}
		if strings.Contains(s.Run, "check") && strings.Contains(s.Run, "--mode local") {
			local = s
		}
		if strings.Contains(s.Run, "check") && strings.Contains(s.Run, "--mode ci") {
			ci = s
		}
	}
	for name, s := range map[string]*ciStep{"go vet": vet, "go test": test, "go build": build, "check --mode local": local, "check --mode ci": ci} {
		if s == nil {
			t.Errorf("missing step: %s", name)
		}
	}
	if local != nil && local.ContinueOnError {
		t.Error("the --mode local step must be blocking (no continue-on-error)")
	}
	if ci != nil && !ci.ContinueOnError {
		t.Error("the --mode ci step must have continue-on-error: true")
	}
}
