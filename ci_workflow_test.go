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

func TestCIWorkflowStepOrder(t *testing.T) {
	wf, _ := loadCI(t)
	steps := wf.Jobs["ci"].Steps
	idx := func(pred func(ciStep) bool) int {
		for i, s := range steps {
			if pred(s) {
				return i
			}
		}
		return -1
	}
	runHas := func(subs ...string) func(ciStep) bool {
		return func(s ciStep) bool {
			for _, sub := range subs {
				if !strings.Contains(s.Run, sub) {
					return false
				}
			}
			return true
		}
	}
	signers := idx(runHas("if [ -f workflow/allowed_signers ]", "git config --local gpg.ssh.allowedSignersFile workflow/allowed_signers"))
	vet := idx(runHas("go vet"))
	test := idx(runHas("go test"))
	build := idx(runHas("go build"))
	local := idx(runHas("check", "--mode local"))
	ci := idx(runHas("check", "--mode ci"))
	order := []struct {
		name string
		i    int
	}{{"go vet", vet}, {"go test", test}, {"go build", build}, {"check --mode local", local}, {"check --mode ci", ci}}
	for k, o := range order {
		if o.i < 0 {
			t.Fatalf("missing step %s", o.name)
		}
		if k > 0 && order[k-1].i >= o.i {
			t.Errorf("step %s must come after %s", o.name, order[k-1].name)
		}
	}
	if signers < 0 {
		t.Fatal("missing step that configures gpg.ssh.allowedSignersFile from workflow/allowed_signers")
	}
	if signers >= local {
		t.Error("the allowed-signers step must run before the --mode local check")
	}
	for _, i := range []int{local, ci} {
		if !strings.HasPrefix(strings.TrimSpace(steps[i].Run), "./dist/") {
			t.Errorf("check step %q must run the built binary under ./dist/", steps[i].Run)
		}
	}
}
