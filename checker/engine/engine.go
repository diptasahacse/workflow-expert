// Package engine loads the declarative rules and runs them over a project.
package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	kit "workflowkit"
	"workflowkit/checker/approval"
	"workflowkit/checker/doc"
	"workflowkit/checker/finding"
	"workflowkit/checker/graph"
	"workflowkit/checker/pathglob"
	"workflowkit/checker/protect"
	"workflowkit/checker/schema"
)

// configPath is where the project config lives, relative to the project root.
const configPath = "workflow/config.yaml"

// Trust anchors, relative to the project root.
const (
	rolesPath    = "workflow/roles.yaml"
	patternsPath = "workflow/protected-paths.yaml"
)

// Rule is one declarative rule file. Emits lists the finding rule IDs the
// rule's check may produce; findings outside it are dropped.
type Rule struct {
	ID         string   `yaml:"id"`
	Check      string   `yaml:"check"`
	Severity   string   `yaml:"severity"`
	Core       bool     `yaml:"core"`
	Enforces   string   `yaml:"enforces"`
	NextAction string   `yaml:"next_action"`
	Emits      []string `yaml:"emits"`
}

// Config is the per-project tuning in workflow/config.yaml. Core rules ignore it.
type Config struct {
	Disable  []string          `yaml:"disable"`
	Severity map[string]string `yaml:"severity"`
	Ignore   []string          `yaml:"ignore"`
}

// Context is what a check sees.
type Context struct {
	Root string
	Docs []doc.Doc
	// AllDocs is Docs without the config ignore filter; core checks read it so
	// ignored paths cannot hide approved documents.
	AllDocs []doc.Doc
	Graph   *graph.Graph
	// Changed is the repo-relative, slash-separated list of changed files. In
	// precommit and ci, nil means UNKNOWN (reported as protect.unknown-changes);
	// an empty non-nil slice means no changes.
	Changed []string
	Mode    string

	Git      approval.GitRunner
	Roles    approval.Roles
	Patterns []string
	// Base is the resolved base revision in precommit and ci (empty in local).
	Base string

	graphFindings []finding.Finding
}

// CheckFunc is a built-in check.
type CheckFunc func(*Context) []finding.Finding

// Builtins maps a rule file's `check` name to its implementation.
var Builtins = map[string]CheckFunc{
	"schema-valid":          checkSchemaValid,
	"unique-ids":            graphCheck("graph.duplicate-id"),
	"refs-resolve":          graphCheck("graph.dangling-ref"),
	"no-cycles":             graphCheck("graph.cycle"),
	"superseded-dependency": graphCheck("graph.superseded-dependency"),
	"approval-valid":        checkApprovalValid,
	"protected-paths":       checkProtectedPaths,
}

func checkSchemaValid(c *Context) []finding.Finding {
	var out []finding.Finding
	for _, d := range c.Docs {
		out = append(out, schema.Validate(d)...)
	}
	return out
}

// graphCheck returns the graph-building findings with the given rule ID.
func graphCheck(ruleID string) CheckFunc {
	return func(c *Context) []finding.Finding {
		var out []finding.Finding
		for _, f := range c.graphFindings {
			if f.RuleID == ruleID {
				out = append(out, f)
			}
		}
		return out
	}
}

func parseRule(name string, data []byte) (Rule, error) {
	var r Rule
	if err := yaml.Unmarshal(data, &r); err != nil {
		return Rule{}, fmt.Errorf("rule file %s: %w", name, err)
	}
	if r.ID == "" || r.Check == "" {
		return Rule{}, fmt.Errorf("rule file %s: id and check are required", name)
	}
	return r, nil
}

// LoadRules reads the embedded rule files, sorted by id.
func LoadRules() ([]Rule, error) {
	entries, err := fs.ReadDir(kit.Rules, "rules")
	if err != nil {
		return nil, err
	}
	var rules []Rule
	for _, e := range entries {
		data, err := fs.ReadFile(kit.Rules, path.Join("rules", e.Name()))
		if err != nil {
			return nil, err
		}
		r, err := parseRule(e.Name(), data)
		if err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].ID < rules[j].ID })
	return rules, nil
}

func loadConfig(root string) (Config, error) {
	var c Config
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(configPath)))
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := yaml.Unmarshal(data, &c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", configPath, err)
	}
	return c, nil
}

var notVerified = []string{
	"whether documents, decisions and designs are correct or sufficient (humans judge quality)",
	"whether approvals reflect informed judgment",
	"code-level behavior (not covered in this phase)",
}

// ScanDirs are the directories, relative to the project root, whose .md files
// are loaded as documents. A missing directory is fine.
var ScanDirs = []string{"docs", "roles", "workflow/roles"}

// Options tunes a run. Base is the git revision that trust anchors
// (workflow/roles.yaml, workflow/protected-paths.yaml) are read from in
// precommit and ci modes; empty means HEAD (precommit) or origin/main (ci).
type Options struct{ Base string }

// Run checks the project at root with the embedded rules.
func Run(root, mode string, changed []string) (finding.Report, error) {
	return RunWithOptions(root, mode, changed, Options{})
}

// RunWithOptions is Run with explicit options.
func RunWithOptions(root, mode string, changed []string, opts Options) (finding.Report, error) {
	rules, err := LoadRules()
	if err != nil {
		return finding.Report{}, err
	}
	return runWithOpts(root, mode, changed, rules, opts)
}

func runWith(root, mode string, changed []string, rules []Rule) (finding.Report, error) {
	return runWithOpts(root, mode, changed, rules, Options{})
}

var baseRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/~^@-]*$`)

// ValidBase reports whether base is an acceptable git revision argument.
func ValidBase(base string) bool { return baseRe.MatchString(base) }

// ignoreFunc returns the config ignore filter for the document loaders.
func ignoreFunc(cfg Config) func(rel string) bool {
	return func(rel string) bool {
		for _, g := range cfg.Ignore {
			if pathglob.Match(g, rel) {
				return true
			}
		}
		return false
	}
}

// readAtBase returns the file's bytes at the base revision; ok is false when
// the file does not exist there.
func readAtBase(g approval.GitRunner, root, base, rel string) (data []byte, ok bool, err error) {
	out, err := g.Run(root, "ls-tree", "-r", "--name-only", base, "--", rel)
	if err != nil {
		return nil, false, fmt.Errorf("reading %s at %s: %w", rel, base, err)
	}
	if strings.TrimSpace(out) == "" {
		return nil, false, nil
	}
	s, err := g.Run(root, "show", base+":"+rel)
	if err != nil {
		return nil, false, fmt.Errorf("reading %s at %s: %w", rel, base, err)
	}
	return []byte(s), true, nil
}

// loadAnchors loads roles and protected patterns. In precommit and ci they come
// from the base revision, never from the change under review.
// The resolved base revision is returned (empty in local mode).
func loadAnchors(g approval.GitRunner, root, mode string, opts Options) (approval.Roles, []string, string, error) {
	if mode == "local" {
		roles, err := approval.LoadRoles(filepath.Join(root, "workflow", "roles.yaml"))
		if err != nil {
			return nil, nil, "", err
		}
		patterns, err := protect.LoadPatterns(root)
		return roles, patterns, "", err
	}
	base := opts.Base
	if base == "" {
		base = "HEAD"
		if mode == "ci" {
			base = "origin/main"
		}
	}
	// validated before any git call
	if !ValidBase(base) {
		return nil, nil, "", fmt.Errorf("invalid base revision %q", base)
	}
	roles := approval.Roles{}
	data, ok, err := readAtBase(g, root, base, rolesPath)
	if err != nil {
		return nil, nil, "", err
	}
	if ok {
		if roles, err = approval.ParseRoles(data); err != nil {
			return nil, nil, "", fmt.Errorf("%s at %s: %w", rolesPath, base, err)
		}
	}
	patterns := append([]string(nil), protect.DefaultPatterns...)
	data, ok, err = readAtBase(g, root, base, patternsPath)
	if err != nil {
		return nil, nil, "", err
	}
	if ok {
		if patterns, err = protect.ParsePatterns(data); err != nil {
			return nil, nil, "", fmt.Errorf("%s at %s: %w", patternsPath, base, err)
		}
	}
	return roles, patterns, base, nil
}

func runWithOpts(root, mode string, changed []string, rules []Rule, opts Options) (finding.Report, error) {
	if mode != "local" && mode != "precommit" && mode != "ci" {
		return finding.Report{}, fmt.Errorf("unknown mode %q (want local, precommit or ci)", mode)
	}
	cfg, err := loadConfig(root)
	if err != nil {
		return finding.Report{}, err
	}
	for _, r := range rules {
		if _, ok := Builtins[r.Check]; !ok {
			return finding.Report{}, fmt.Errorf("rule %s: unknown check %q", r.ID, r.Check)
		}
	}

	docs, out := doc.LoadDirsFilter(root, ScanDirs, ignoreFunc(cfg))
	g, gf := graph.Build(docs)
	allDocs, _ := doc.LoadDirsFilter(root, ScanDirs, nil) // parse errors already reported via the filtered load
	git := NewGit()
	roles, patterns, base, err := loadAnchors(git, root, mode, opts)
	if err != nil {
		return finding.Report{}, err
	}
	ctx := &Context{Root: root, Docs: docs, AllDocs: allDocs, Graph: g, Changed: changed, Mode: mode, graphFindings: gf,
		Git: git, Roles: roles, Patterns: patterns, Base: base}

	known := map[string]Rule{}
	for _, r := range rules {
		known[r.ID] = r
	}
	disabled := map[string]bool{}
	seen := map[string]bool{}
	for _, id := range cfg.Disable {
		if seen[id] {
			continue
		}
		seen[id] = true
		r, ok := known[id]
		switch {
		case !ok:
			out = append(out, configFinding("config.unknown-rule", finding.SevWarn, finding.FixHere,
				fmt.Sprintf("config disables unknown rule %q", id)))
		case r.Core:
			out = append(out, configFinding("config.core-rule-override", finding.SevError, finding.DecisionNeeded,
				fmt.Sprintf("config tries to disable core rule %q; core rules cannot be disabled", id)))
		default:
			disabled[id] = true
		}
	}
	// sevOverride holds only valid overrides for known, tunable rules.
	sevOverride := map[string]string{}
	for _, id := range sortedKeys(cfg.Severity) {
		sev := cfg.Severity[id]
		r, ok := known[id]
		switch {
		case !ok:
			out = append(out, configFinding("config.unknown-rule", finding.SevWarn, finding.FixHere,
				fmt.Sprintf("config sets severity for unknown rule %q", id)))
		case sev != "error" && sev != "warn":
			out = append(out, configFinding("config.invalid-severity", finding.SevError, finding.FixHere,
				fmt.Sprintf("config sets severity of rule %q to %q; allowed values are \"error\" and \"warn\"", id, sev)))
		case r.Core:
			out = append(out, configFinding("config.core-rule-override", finding.SevError, finding.DecisionNeeded,
				fmt.Sprintf("config tries to change the severity of core rule %q; core rules cannot be overridden", id)))
		default:
			sevOverride[id] = sev
		}
	}

	for _, r := range rules {
		if disabled[r.ID] {
			continue
		}
		emits := map[string]bool{}
		for _, e := range r.Emits {
			emits[e] = true
		}
		for _, f := range Builtins[r.Check](ctx) {
			if len(emits) > 0 && !emits[f.RuleID] {
				continue
			}
			out = append(out, stamp(f, r, sevOverride))
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.RuleID != b.RuleID {
			return a.RuleID < b.RuleID
		}
		if a.Location != b.Location {
			return a.Location < b.Location
		}
		return a.Message < b.Message
	})
	return finding.Report{Mode: mode, Findings: out, NotVerified: append([]string(nil), notVerified...)}, nil
}

func stamp(f finding.Finding, r Rule, sevOverride map[string]string) finding.Finding {
	if s, ok := sevOverride[r.ID]; ok {
		f.Severity = finding.Severity(s)
	} else if r.Severity != "" {
		f.Severity = finding.Severity(r.Severity)
	}
	if r.NextAction != "" && f.NextAction == "" {
		f.NextAction = finding.NextAction(r.NextAction)
	}
	if f.Enforces == "" {
		f.Enforces = r.Enforces
	}
	return f
}

func configFinding(rule string, sev finding.Severity, next finding.NextAction, msg string) finding.Finding {
	return finding.Finding{
		RuleID: rule, Severity: sev, Location: configPath, Message: msg, NextAction: next,
		Enforces: "Core rules cannot be disabled or overridden by project settings; tunable rules change only through valid config",
	}
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
