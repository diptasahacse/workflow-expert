# Workflow Kit — Phase 0 (Thin Slice) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the smallest end-to-end version of the AI-tool-independent workflow kit: a Go checker (`wf`) that validates documents, builds the traceability graph, verifies signed approvals and protected paths, and answers `status` / `next`, plus the vision and plan stage documents, five roles and two core skills, proven by a tiny-vision conformance scenario and CI on Windows, Linux and macOS.

**Architecture:** One Go module at the repository root. The checker lives under `checker/`, with one small package per responsibility. JSON Schemas, declarative rule files and the role-selection table live in the kit tree and are embedded into the single binary through a root `kit` package. Documents are Markdown with YAML front matter; all workflow state is derived from them on every run.

**Tech Stack:** Go 1.22+, `gopkg.in/yaml.v3`, `github.com/santhosh-tekuri/jsonschema/v5`, Go standard `testing`, git (called as a subprocess), GitHub Actions.

**Spec:** `docs/superpowers/specs/2026-11-26-ai-agnostic-dev-workflow-design.md` (sections 5, 8.1, 8.3, 9, 11, 13). Executors read the spec and this plan.

## Global Constraints

- One self-contained binary built from one source for Windows/macOS/Linux.
- Windows is a first-class platform (the owner's environment); no dependence on a Unix shell.
- JSON Schema per document type, versioned with the kit; each document records its schema version (`schema: decision@1`).
- Free text may be in any language (including Bengali); schema fields are English.
- Offline operation except for commands that need the network; the kit's programs send no data anywhere.
- State is derived from the documents on every run; no separate database; `state.yaml` is generated, never hand-edited. (The content-hash cache is deferred to a later phase.)
- Output is a JSON report plus a short human summary. Each finding has `rule_id`, `severity`, `location`, `message`, `enforces`, `next_action`, where `next_action` is one of `fix_here`, `upstream_issue`, `decision_needed` (never a waiver). Exit codes: `0` pass, `1` fail, `2` checker error.
- Core rules (approval authenticity, protected paths) cannot be overridden or disabled by project settings; tunable rules change only through project config.
- Approvals are signed commits verified against a roles file; agents never hold approver keys.
- Decision front matter contract (every task that writes or validates decisions uses exactly these fields): `schema, id, title, status (draft|proposed|approved|superseded), tier (major|minor), reversibility (reversible|irreversible), depends_on, supersedes, drivers, assumptions, review_by (optional, YYYY-MM-DD), approved_by (optional, list of {role, ref})`.
- Exit-code and finding names above are the contract between Tasks 2, 3, 8, 12 and 15.

## Review Focus

1. A front-matter file saved by a Windows editor (CRLF line endings, UTF-8 BOM) must parse exactly like a Unix file. (Task 4)
2. Bengali text in titles and bodies must survive parsing and appear unescaped in JSON and summary output. (Tasks 3, 4)
3. An unquoted YAML date such as `review_by: 2027-03-01`, a missing `schema:` field, and an unknown version such as `decision@9` must each give a clear finding, never a crash. (Task 5)
4. A decision that depends on itself, a dependency cycle across files, and the same ID in two directories must each be reported once with the offending IDs. (Task 7)
5. Protected-path matching must not be bypassed by backslashes, `..` segments or letter case (`WORKFLOW\Checker\x.go`), and `status` on a project with no `docs/` directory must report "no visions" with exit code 0. (Tasks 10, 11)

---

### Task 1: Repository bootstrap and seeded decision log

**Files:**
- Create: `.gitignore`, `README.md`, `VERSION` (content `0.0.1`), `docs/bootstrap.md`
- Create: `docs/decisions/D-001-checker-go-binary.md`, `D-002-json-schema-docs.md`, `D-003-markdown-front-matter.md`, `D-004-signed-commit-approvals.md`, `D-005-neutral-source-and-adapters.md`, `D-006-thin-slice-first.md`

**Interfaces:**
- Produces: the decision file format every later task validates (see the decision contract in Global Constraints) and the folder convention `docs/decisions/D-NNN-<slug>.md`.

- [ ] **Step 1:** Run `git init`, and confirm `go version` prints 1.22 or newer. If Go is missing, stop and tell the owner to install it.
- [ ] **Step 2:** Write `docs/bootstrap.md`: until the checker core exists (end of Task 12) the kit is built under manual discipline — same templates, decision log and approvals, done by hand; from Task 12 onward `wf check` must pass before every commit.
- [ ] **Step 3:** Write the six decision files from the spec (sections 4, 9, 10, 13). Each has the exact front matter contract, `status: proposed`, `tier: major`, and a body with Need, Decision, Rejected options and Why, copied from the spec. D-001 records Go as the checker language with the spec's "builder may revisit, must record" note.
- [ ] **Step 4:** Verify: `git status --short` lists exactly these files; `git log` is empty.
- [ ] **Step 5: Commit**

```bash
git add -A && git commit -m "chore: bootstrap repository and seed kit decision log"
```

### Task 2: CLI skeleton and exit codes

**Files:**
- Create: `go.mod` (`module workflowkit`), `cmd/wf/main.go`, `checker/cli/cli.go`
- Test: `checker/cli/cli_test.go`

**Interfaces:**
- Produces: `func Run(args []string, stdout, stderr io.Writer) int` in package `cli`. Exit codes: `ExitPass = 0`, `ExitFail = 1`, `ExitError = 2` as exported constants.

- [ ] **Step 1: Write the failing tests**

```go
func TestUnknownCommandIsCheckerError(t *testing.T) {
	var out, errb bytes.Buffer
	code := Run([]string{"nope"}, &out, &errb)
	if code != ExitError { t.Fatalf("code = %d, want %d", code, ExitError) }
	if !strings.Contains(errb.String(), "unknown command") { t.Fatal("stderr missing message") }
}
func TestVersionPrintsVersionFile(t *testing.T) {
	var out, errb bytes.Buffer
	if Run([]string{"version"}, &out, &errb) != ExitPass { t.Fatal("non-zero") }
	if strings.TrimSpace(out.String()) != "0.0.1" { t.Fatalf("got %q", out.String()) }
}
```

- [ ] **Step 2:** Run `go test ./checker/cli/ -v`. Expected: FAIL, `Run` undefined.
- [ ] **Step 3:** Implement `Run` with a command table (`version` now; later tasks add `check`, `status`, `next`). The version string comes from the root `VERSION` file: create root `kit.go` (package `kit`, `//go:embed VERSION`, `var Version string`) and import it from `cli`. Later tasks extend `kit.go` with more embeds (schemas, rules, the roles table). `cmd/wf/main.go` calls `os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))`.
- [ ] **Step 4:** Run `go test ./checker/cli/ -v`. Expected: PASS. Run `go build ./cmd/wf` and `./wf version` (Windows: `wf.exe version`); expected `0.0.1`.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: add wf CLI skeleton with exit codes"`

### Task 3: Findings and report

**Files:**
- Create: `checker/finding/finding.go`
- Test: `checker/finding/finding_test.go`

**Interfaces:**
- Produces:
  - `type Severity string` with `SevError = "error"`, `SevWarn = "warn"`; `type NextAction string` with `FixHere = "fix_here"`, `UpstreamIssue = "upstream_issue"`, `DecisionNeeded = "decision_needed"`.
  - `type Finding struct { RuleID string; Severity Severity; Location string; Message string; Enforces string; NextAction NextAction }` with JSON tags `rule_id, severity, location, message, enforces, next_action`.
  - `type Report struct { Mode string; Findings []Finding; NotVerified []string }`; `func (r Report) ExitCode() int`; `func (r Report) JSON() ([]byte, error)`; `func (r Report) Summary() string`.

- [ ] **Step 1: Write the failing tests**

```go
func TestExitCodeFailsOnlyOnError(t *testing.T) {
	if (Report{}).ExitCode() != 0 { t.Fatal("empty report must pass") }
	w := Report{Findings: []Finding{{Severity: SevWarn}}}
	if w.ExitCode() != 0 { t.Fatal("warn-only must pass") }
	e := Report{Findings: []Finding{{Severity: SevError}}}
	if e.ExitCode() != 1 { t.Fatal("error must fail") }
}
func TestJSONKeepsBengaliUnescaped(t *testing.T) {
	r := Report{Findings: []Finding{{RuleID: "x", Severity: SevError, Message: "শিরোনাম নেই"}}}
	b, _ := r.JSON()
	if !strings.Contains(string(b), "শিরোনাম নেই") { t.Fatalf("escaped: %s", b) }
	if !strings.Contains(string(b), `"next_action"`) { t.Fatal("missing next_action key") }
}
func TestSummaryListsNotVerified(t *testing.T) {
	s := Report{NotVerified: []string{"semantic quality of requirements"}}.Summary()
	if !strings.Contains(s, "Not verified by machine") { t.Fatal(s) }
}
```

- [ ] **Step 2:** Run `go test ./checker/finding/ -v`. Expected: FAIL (undefined).
- [ ] **Step 3:** Implement the types and methods. `JSON()` uses `json.Encoder` with `SetEscapeHTML(false)` and `SetIndent`. `Summary()` prints counts per severity, each finding as `rule_id location: message`, and a "Not verified by machine" list.
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: add findings and report types"`

### Task 4: Front-matter parser and document loader

**Files:**
- Create: `checker/doc/doc.go`
- Test: `checker/doc/doc_test.go`; fixtures in `checker/doc/testdata/` (`unix.md`, `crlf_bom.md`, `bengali.md`, `unclosed.md`, `nofm.md`)

**Interfaces:**
- Consumes: `finding.Finding`.
- Produces:
  - `type Doc struct { Path string; Fields map[string]any; Body string }` and accessor `func (d Doc) String(key string) string`, `func (d Doc) Strings(key string) []string`.
  - `func Parse(path string, data []byte) (Doc, error)`; errors `ErrNoFrontMatter`, `ErrUnclosedFrontMatter`, `ErrBadYAML` (use `errors.Is`).
  - `func LoadDirs(root string, dirs []string) ([]Doc, []finding.Finding)` — walks each of `dirs` under `root` for `.md` files, skips `INDEX.md` and `README.md`, reports a finding `doc.parse` (error, `fix_here`) for files that fail to parse. Paths in `Doc.Path` use forward slashes relative to `root`.

- [ ] **Step 1: Write the failing tests**

```go
func TestCRLFAndBOMParseLikeUnix(t *testing.T) {
	u, _ := Parse("a.md", mustRead(t, "testdata/unix.md"))
	w, err := Parse("a.md", mustRead(t, "testdata/crlf_bom.md"))
	if err != nil { t.Fatal(err) }
	if w.String("id") != u.String("id") || w.String("title") != u.String("title") { t.Fatal("differs") }
}
func TestBengaliTitleSurvives(t *testing.T) {
	d, _ := Parse("b.md", mustRead(t, "testdata/bengali.md"))
	if d.String("title") != "ভিশন যাচাই" { t.Fatalf("got %q", d.String("title")) }
}
func TestUnclosedFrontMatter(t *testing.T) {
	_, err := Parse("c.md", mustRead(t, "testdata/unclosed.md"))
	if !errors.Is(err, ErrUnclosedFrontMatter) { t.Fatal(err) }
}
func TestLoadDirsSkipsIndexAndReportsBadFiles(t *testing.T) {
	docs, fs := LoadDirs("testdata/tree", []string{"docs"})
	if len(docs) != 1 || len(fs) != 1 || fs[0].RuleID != "doc.parse" { t.Fatalf("%d docs %v", len(docs), fs) }
}
```
(`testdata/tree/docs/` holds one valid doc, one `INDEX.md`, one file with no front matter.)

- [ ] **Step 2:** Run `go test ./checker/doc/ -v`. Expected: FAIL.
- [ ] **Step 3:** Implement. Strip a leading UTF-8 BOM, normalize `\r\n` to `\n`, require the first line to be `---`, find the closing `---` line, decode the front matter with `yaml.v3` into `map[string]any`.
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: parse front matter and load documents"`

### Task 5: Schema validation with the decision schema

**Files:**
- Create: `schemas/decision@1.json`, `checker/schema/schema.go`; extend `kit.go` with `//go:embed schemas/*.json` as `var Schemas embed.FS`
- Test: `checker/schema/schema_test.go`; fixtures in `checker/schema/testdata/`

**Interfaces:**
- Consumes: `doc.Doc`, `finding.Finding`, `kit.Schemas`.
- Produces: `func Validate(d doc.Doc) []finding.Finding`. Rule IDs: `schema.missing-version` (no `schema:` field), `schema.unknown` (no matching file in `kit.Schemas`), `schema.invalid` (one finding per violation, `location` = `<path>#<json-pointer>`). All `fix_here`, severity `error`.

- [ ] **Step 1: Write the failing tests**

```go
func TestValidDecisionPasses(t *testing.T) {
	if f := Validate(load(t, "testdata/decision_ok.md")); len(f) != 0 { t.Fatal(f) }
}
func TestMissingTierIsInvalid(t *testing.T) {
	f := Validate(load(t, "testdata/decision_no_tier.md"))
	if len(f) != 1 || f[0].RuleID != "schema.invalid" || !strings.HasSuffix(f[0].Location, "#/tier") { t.Fatal(f) }
}
func TestUnquotedDateIsAccepted(t *testing.T) { // review_by: 2027-03-01
	if f := Validate(load(t, "testdata/decision_date.md")); len(f) != 0 { t.Fatal(f) }
}
func TestUnknownAndMissingSchemaVersion(t *testing.T) {
	if f := Validate(load(t, "testdata/decision_v9.md")); f[0].RuleID != "schema.unknown" { t.Fatal(f) }
	if f := Validate(load(t, "testdata/no_schema.md")); f[0].RuleID != "schema.missing-version" { t.Fatal(f) }
}
```

- [ ] **Step 2:** Run `go test ./checker/schema/ -v`. Expected: FAIL.
- [ ] **Step 3:** Write `decision@1.json` for the decision contract in Global Constraints (required: `schema, id, title, status, tier, reversibility, depends_on, supersedes, drivers, assumptions`; `id` pattern `^D-[0-9]{3,}$`; enums as listed; `review_by` pattern `^\d{4}-\d{2}-\d{2}$`). Implement `Validate`: `yaml.v3` decodes unquoted dates as `time.Time`, so normalize any `time.Time` value in the fields to its `YYYY-MM-DD` string before validating; compile schemas lazily and cache by name; map the library's validation errors to JSON pointers.
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: validate documents against JSON Schema (decision@1)"`

### Task 6: Remaining thin-slice schemas

**Files:**
- Create: `schemas/vision@1.json`, `schemas/plan@1.json`, `schemas/approval-record@1.json`, `schemas/role@1.json`
- Test: `checker/schema/schemas_test.go`; fixtures `testdata/{vision,plan,approval,role}_{ok,bad}.md`

**Interfaces:**
- Produces schema contracts later tasks rely on:
  - `vision@1`: `schema, id (V-<slug-or-number>), title, status (draft|approved|superseded|abandoned), size (light|full), open_items (list of strings), parked_for_plan (list), decisions (list of D-ids)`.
  - `plan@1`: `schema, id (P-…), title, status, vision (V-id), level (project|module), depends_on, decisions`.
  - `approval-record@1`: `schema, id (AP-…), target (doc id), role, commit (40-hex), date`.
  - `role@1`: `schema, id, title, purpose, stage, reads, produces, never (non-empty list), checklist, skills, report_format, permissions {read: list, write: list}, tier (deep|standard|fast)`.

- [ ] **Step 1:** For each of the four types, write a `_ok` fixture and a `_bad` fixture and one test each: `TestVisionSchema`, `TestPlanSchema`, `TestApprovalRecordSchema`, `TestRoleSchema`, asserting the ok fixture yields zero findings and the bad fixture yields at least one `schema.invalid` with the missing/invalid field in `location`. The `role` bad fixture has an empty `never` list; the `approval-record` bad fixture has a 7-character `commit`.
- [ ] **Step 2:** Run `go test ./checker/schema/ -v`. Expected: the four new tests FAIL (`schema.unknown`).
- [ ] **Step 3:** Write the four schema files to the contracts above.
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: add vision, plan, approval-record and role schemas"`

### Task 7: Reference graph

**Files:**
- Create: `checker/graph/graph.go`
- Test: `checker/graph/graph_test.go`

**Interfaces:**
- Consumes: `doc.Doc`, `finding.Finding`.
- Produces:
  - `type Graph struct { ... }`; `func Build(docs []doc.Doc) (*Graph, []finding.Finding)`.
  - `func (g *Graph) Get(id string) (doc.Doc, bool)`; `func (g *Graph) NeedsReview() []string` (sorted IDs of non-superseded documents whose `depends_on` includes a superseded document).
  - Reference fields followed: `depends_on`, `supersedes`, `drivers`, `assumptions`, `decisions`, `vision`, `target`.
  - Rule IDs (all error, `fix_here` unless noted): `graph.duplicate-id`, `graph.dangling-ref`, `graph.cycle`, `graph.superseded-dependency` (warn, `decision_needed`).

- [ ] **Step 1: Write the failing tests** (docs built in memory with a helper `mk(id, status string, dependsOn ...string)`)

```go
func TestDuplicateIDAcrossDirectories(t *testing.T) {
	_, f := Build([]doc.Doc{mkAt("docs/a/D-001.md", "D-001"), mkAt("docs/b/D-001.md", "D-001")})
	if len(f) != 1 || f[0].RuleID != "graph.duplicate-id" { t.Fatal(f) }
}
func TestSelfDependencyAndCycle(t *testing.T) {
	_, f := Build([]doc.Doc{mk("D-001", "approved", "D-001"), mk("D-002", "approved", "D-003"), mk("D-003", "approved", "D-002")})
	if countRule(f, "graph.cycle") != 2 { t.Fatalf("%v", f) }
}
func TestDanglingReference(t *testing.T) {
	_, f := Build([]doc.Doc{mk("D-001", "approved", "D-404")})
	if f[0].RuleID != "graph.dangling-ref" || !strings.Contains(f[0].Message, "D-404") { t.Fatal(f) }
}
func TestNeedsReviewCascade(t *testing.T) {
	g, _ := Build([]doc.Doc{mk("D-001", "superseded"), mk("D-002", "approved", "D-001"), mk("D-003", "approved")})
	if !reflect.DeepEqual(g.NeedsReview(), []string{"D-002"}) { t.Fatal(g.NeedsReview()) }
}
```

- [ ] **Step 2:** Run `go test ./checker/graph/ -v`. Expected: FAIL.
- [ ] **Step 3:** Implement: index by `id` field, detect cycles with a depth-first search over `depends_on` and report one finding per distinct cycle member set (self-reference counts as a cycle of one).
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: build reference graph with cycle and dangling checks"`

### Task 8: Rule files and engine

**Files:**
- Create: `rules/schema.valid.yaml`, `rules/graph.unique-ids.yaml`, `rules/graph.refs-resolve.yaml`, `rules/graph.no-cycles.yaml`, `rules/graph.superseded-dependency.yaml`; `checker/engine/engine.go`; extend `kit.go` with `//go:embed rules/*.yaml` as `var Rules embed.FS`
- Test: `checker/engine/engine_test.go`; fixtures in `checker/testdata/rules/<rule-id>/{pass,fail}/` (a tiny project tree each)

**Interfaces:**
- Consumes: `doc`, `schema`, `graph`, `finding`, `kit.Rules`.
- Produces:
  - `type Rule struct { ID, Check, Severity string; Core bool; Enforces, NextAction string }` loaded from the YAML (`id, check, severity, core, enforces, next_action`).
  - `type Config struct { Disable []string; Severity map[string]string }` read from `workflow/config.yaml` (missing file = empty config).
  - `type Context struct { Root string; Docs []doc.Doc; Graph *graph.Graph; Changed []string; Mode string }`.
  - `type CheckFunc func(*Context) []finding.Finding`; `var Builtins map[string]CheckFunc` (keys: `schema-valid`, `unique-ids`, `refs-resolve`, `no-cycles`, `superseded-dependency`; Tasks 9–10 add more).
  - `func Run(root, mode string, changed []string) (finding.Report, error)` — loads docs from `docs/` and `roles/`, builds the graph, runs every enabled rule, stamps each finding with the rule's `Enforces`, `Severity`, `NextAction`.
  - Finding `config.core-rule-override` (error) when `Config.Disable` names a core rule; the core rule still runs.

- [ ] **Step 1: Write the failing tests**

```go
func TestTunableRuleCanBeDisabled(t *testing.T) {
	r, _ := Run("testdata/proj_cycle_disable", "ci", nil) // config disables graph.no-cycles
	if hasRule(r, "graph.cycle") { t.Fatal("disabled rule still reported") }
}
func TestCoreRuleCannotBeDisabled(t *testing.T) {
	r, _ := Run("testdata/proj_core_disable", "ci", nil) // config disables approval.valid
	if !hasRule(r, "config.core-rule-override") { t.Fatal("override not reported") }
}
func TestEveryRuleHasPassAndFailFixtures(t *testing.T) {
	for _, rule := range loadAllRules(t) {
		for _, d := range []string{"pass", "fail"} {
			if _, err := os.Stat(filepath.Join("..", "testdata", "rules", rule.ID, d)); err != nil { t.Errorf("%s: missing %s fixture", rule.ID, d) }
		}
	}
}
func TestRuleFixturesBehave(t *testing.T) { /* for each rule: pass fixture -> no finding for that rule; fail fixture -> at least one */ }
```

- [ ] **Step 2:** Run `go test ./checker/engine/ -v`. Expected: FAIL.
- [ ] **Step 3:** Implement the loader and `Run`; write the five rule YAML files (`graph.no-cycles` maps to check `no-cycles` and produces finding rule IDs from Task 7 — the rule's `id` is the rule's own, the finding's `RuleID` stays the check's); create the pass/fail fixtures for every rule.
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: add declarative rule engine with core-rule protection"`

### Task 9: Approval verification

**Files:**
- Create: `checker/approval/approval.go`
- Test: `checker/approval/approval_test.go`

**Interfaces:**
- Produces:
  - `type Roles map[string][]string` (role name → allowed signing-key fingerprints), `func LoadRoles(path string) (Roles, error)` reading `workflow/roles.yaml` (`roles: { tech-lead: [SHA256:…] }`).
  - `type GitRunner interface { Run(dir string, args ...string) (string, error) }`; `type ExecGit struct{}` implementing it with `os/exec` (no shell).
  - `type Result string` with `OK, Unsigned, BadSignature, ExpiredKey, KeyNotInRole, CommitMissing`.
  - `func Verify(g GitRunner, repoDir, commit, role string, roles Roles) Result` — runs `git log -1 --format=%G?%n%GF <commit>` and maps status letter `G` + fingerprint in `roles[role]` to `OK`, `N` to `Unsigned`, `B`/`R` to `BadSignature`, `X`/`Y` to `ExpiredKey`, a good signature with fingerprint not in the role to `KeyNotInRole`, and a non-zero git exit to `CommitMissing`.

- [ ] **Step 1: Write the failing tests** with a fake runner returning canned output

```go
func TestVerifyMatrix(t *testing.T) {
	roles := Roles{"tech-lead": {"SHA256:abc"}}
	cases := []struct{ out string; err error; want Result }{
		{"G\nSHA256:abc\n", nil, OK},
		{"N\n\n", nil, Unsigned},
		{"B\nSHA256:abc\n", nil, BadSignature},
		{"X\nSHA256:abc\n", nil, ExpiredKey},
		{"G\nSHA256:zzz\n", nil, KeyNotInRole},
		{"", errors.New("bad object"), CommitMissing},
	}
	for _, c := range cases {
		if got := Verify(fakeGit{c.out, c.err}, ".", "deadbeef", "tech-lead", roles); got != c.want { t.Errorf("%q: got %s want %s", c.out, got, c.want) }
	}
}
func TestUnknownRoleIsKeyNotInRole(t *testing.T) { /* role absent from roles map with a good signature -> KeyNotInRole */ }
```

- [ ] **Step 2:** Run `go test ./checker/approval/ -v`. Expected: FAIL.
- [ ] **Step 3:** Implement per the Interfaces block.
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: verify signed-commit approvals against a roles file"`

### Task 10: Approval and protected-path rules

**Files:**
- Create: `checker/protect/protect.go`, `rules/approval.valid.yaml` (`core: true`), `rules/protect.paths.yaml` (`core: true`), `workflow/protected-paths.yaml`; extend `checker/engine/engine.go` Builtins with `approval-valid` and `protected-paths`
- Test: `checker/protect/protect_test.go`; extend `engine_test.go`; fixtures under `checker/testdata/rules/approval.valid/` and `protect.paths/`

**Interfaces:**
- Consumes: `approval.Verify`, `approval.Roles`, `engine.Context` (adds `Git approval.GitRunner; Roles approval.Roles; Patterns []string`). Also produces an exported seam for tests in other packages: `var NewGit = func() approval.GitRunner { return approval.ExecGit{} }` in package `engine`; `Run` calls it once per run.
- Produces: `func Matches(changed string, pattern string) bool` — normalizes `\` to `/`, rejects any path containing a `..` segment (returns true, i.e. treated as protected), compares case-insensitively, supports `**` and `*`. Rules: `approval.invalid` — every doc with `status: approved` must be targeted by an `approval-record` whose `Verify` is `OK` (error, `decision_needed`); `protect.changed` — in mode `precommit` or `ci`, every changed path matching a protected pattern needs an approval record in the same changed set, else error `decision_needed`.

- [ ] **Step 1: Write the failing tests**

```go
func TestMatchesIgnoresSlashStyleCaseAndRejectsTraversal(t *testing.T) {
	for _, p := range []string{`WORKFLOW\Checker\x.go`, "workflow/checker/x.go", "workflow/checker/../checker/x.go", "workflow/../workflow/checker/x.go"} {
		if !Matches(p, "workflow/checker/**") { t.Errorf("%q should be protected", p) }
	}
	if Matches("docs/readme.md", "workflow/checker/**") { t.Fatal("false positive") }
}
func TestApprovedDocWithoutValidRecordFails(t *testing.T) { /* engine on fixture: approved decision, no record -> approval.invalid */ }
func TestApprovedDocWithValidRecordPasses(t *testing.T)  { /* fake git returns G + role fingerprint -> no finding */ }
func TestProtectedChangeNeedsApproval(t *testing.T)      { /* mode ci, Changed=[workflow/roles.yaml], no record -> protect.changed */ }
```

- [ ] **Step 2:** Run `go test ./checker/protect/ ./checker/engine/ -v`. Expected: FAIL.
- [ ] **Step 3:** Implement `Matches`, the two built-in checks, the two core rule files, and `workflow/protected-paths.yaml` listing `workflow/roles.yaml`, `rules/**`, `schemas/**`, `checker/**`, `docs/decisions/**`.
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: add core approval and protected-path rules"`

### Task 11: Role selection table, state, `status` and `next`

**Files:**
- Create: `stages/roles-table.yaml` (embedded via `kit.go`), `checker/state/state.go`
- Test: `checker/state/state_test.go`

**Interfaces:**
- Consumes: `graph.Graph`, `doc.Doc`.
- Produces:
  - `type VisionState struct { ID, Status, Size string; OpenItems int; Approved bool; HasPlan bool; PlanNeedsReview int }`; `type State struct { Visions []VisionState }`; `func Derive(g *graph.Graph, approvedIDs map[string]bool) State`.
  - `type Action struct { Kind string; Doc string; Roles []string; Reason string }` with `Kind` one of `ask_user`, `run_roles`, `approve`, `blocked`, `none`; `func Next(v VisionState, table RolesTable) Action`; `func LoadRolesTable() (RolesTable, error)` reading the embedded table (stage + size → role list; thin slice: stages `vision` and `plan`).
  - `func (s State) Text() string` — the `status` output; for zero visions it returns exactly `no visions`.
  - `Next` rules, applied in this order: (1) vision `draft` with `OpenItems > 0` → `ask_user`; (2) vision `draft` with no open items → `run_roles` (the vision roles from the table for its size); (3) vision `approved` without a plan → `run_roles` (`plan-author`); (4) plan present with `PlanNeedsReview > 0` → `ask_user` (a decision is needed); (5) plan present and not yet approved → `approve`; (6) everything approved → `none`.

- [ ] **Step 1: Write the failing tests** (table-driven over `VisionState` values)

```go
func TestNextTable(t *testing.T) {
	cases := []struct{ v VisionState; kind string }{
		{VisionState{Status: "draft", OpenItems: 2}, "ask_user"},
		{VisionState{Status: "draft", Size: "full"}, "run_roles"},
		{VisionState{Status: "approved", Approved: true}, "run_roles"}, // plan-author
		{VisionState{Status: "approved", Approved: true, HasPlan: true, PlanNeedsReview: 1}, "ask_user"},
		{VisionState{Status: "approved", Approved: true, HasPlan: true}, "approve"},
	}
	for i, c := range cases { if got := Next(c.v, table(t)).Kind; got != c.kind { t.Errorf("case %d: %s != %s", i, got, c.kind) } }
}
func TestStatusOfEmptyProject(t *testing.T) {
	if (State{}).Text() != "no visions" { t.Fatal("wrong empty text") }
}
func TestFullAndLightPickDifferentRoles(t *testing.T) { /* table: full vision -> 4 reviewers, light -> 1 */ }
```

- [ ] **Step 2:** Run `go test ./checker/state/ -v`. Expected: FAIL.
- [ ] **Step 3:** Write `stages/roles-table.yaml` (stage → size → roles: vision full = `interviewer`, `vision-reviewer-architecture`, `impact-analyst`; vision light = `interviewer`; plan full/light = `plan-author`, `plan-adversary`) and implement the package.
- [ ] **Step 4:** Run the tests. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: derive state and compute the next allowed action"`

### Task 12: Wire `check`, `status` and `next` into the CLI

**Files:**
- Modify: `checker/cli/cli.go`
- Test: `checker/cli/cli_test.go`; fixture projects `checker/cli/testdata/{empty,bad,good}/`

**Interfaces:**
- Consumes: `engine.Run`, `state.Derive`, `state.Next`, `finding.Report`.
- Produces commands: `wf check [--root DIR] [--mode local|precommit|ci] [--json]`, `wf status [--root DIR]`, `wf next [--root DIR]`. `check` prints the human summary (or JSON with `--json`) and returns the report's exit code; `precommit` takes `Changed` from `git diff --cached --name-only`, `ci` from `git diff --name-only <base>...HEAD` with `--base` (default `origin/main`); a failing git call is a checker error (`ExitError`).

- [ ] **Step 1: Write the failing tests**

```go
func TestCheckBadProjectFails(t *testing.T) {
	var out, errb bytes.Buffer
	code := Run([]string{"check", "--root", "testdata/bad", "--json"}, &out, &errb)
	if code != ExitFail || !strings.Contains(out.String(), `"rule_id"`) { t.Fatalf("%d %s", code, out.String()) }
}
func TestCheckGoodProjectPasses(t *testing.T) { /* testdata/good -> ExitPass */ }
func TestStatusAndNextOnEmptyProject(t *testing.T) {
	var out, errb bytes.Buffer
	if Run([]string{"status", "--root", "testdata/empty"}, &out, &errb) != ExitPass || strings.TrimSpace(out.String()) != "no visions" { t.Fatal(out.String()) }
	if Run([]string{"next", "--root", "testdata/empty"}, &out, &errb) != ExitPass { t.Fatal("next must not fail on empty project") }
}
func TestCheckerErrorOnMissingRoot(t *testing.T) { /* --root testdata/nope -> ExitError */ }
```

- [ ] **Step 2:** Run `go test ./checker/cli/ -v`. Expected: FAIL.
- [ ] **Step 3:** Implement flag parsing with the standard `flag` package per command, using `filepath` for every path.
- [ ] **Step 4:** Run `go test ./...`. Expected: PASS. Then run `go run ./cmd/wf check --root . --mode local`; expected exit `0` against this repository's seeded decisions (fix any schema mismatch in the Task 1 files, not in the schema).
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: add check, status and next commands"`. From this commit on, `wf check` must pass before every commit.

### Task 13: Five roles and two core skills

**Files:**
- Create: `roles/interviewer.md`, `roles/impact-analyst.md`, `roles/vision-reviewer-architecture.md`, `roles/plan-author.md`, `roles/plan-adversary.md`
- Create: `skills/core/interview-technique/SKILL.md`, `skills/core/decision-brief/SKILL.md`

**Interfaces:**
- Consumes: `role@1` schema (Task 6). Skill files use the SKILL.md format: front matter `name`, `description`, then instructions.
- Produces: role ids `interviewer`, `impact-analyst`, `vision-reviewer-architecture`, `plan-author`, `plan-adversary` (the names `stages/roles-table.yaml` uses).

- [ ] **Step 1:** Run `go run ./cmd/wf check --root . --mode local`; expected PASS (baseline).
- [ ] **Step 2:** Write each role to the `role@1` contract with content from spec sections 8.1, 8.3 and 11: `never` always includes `decide`, `approve`, `edit protected paths`; reviewers and the adversary have `permissions.write: []`; `tier` is `deep` for `plan-author`, `plan-adversary`, `vision-reviewer-architecture` and `standard` for `interviewer`, `impact-analyst`. The interviewer's checklist is the vision-stage coverage checklist and question types; the plan-adversary's checklist is failure cases, scale limits, attack paths.
- [ ] **Step 3:** Write the two skills: `interview-technique` (question types, option + recommendation format, "help me decide" behavior, batching, pause/resume) and `decision-brief` (the full decision-brief fields from spec section 8.3).
- [ ] **Step 4:** Run `go run ./cmd/wf check --root . --mode local`. Expected: PASS, with the five roles validated as `role@1`. Add a temporary role with an empty `never` list; expected FAIL with `schema.invalid`; delete it.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: add thin-slice roles and core skills"`

### Task 14: Vision and plan stage documents, templates, entry file

**Files:**
- Create: `stages/01-vision.md`, `stages/03-plan.md`, `stages/change-flow.md`, `AGENTS.md.template`
- Create: `templates/vision.md`, `templates/decision.md`, `templates/plan.md`, `templates/approval-record.md`, `templates/open-items.md`

**Interfaces:**
- Consumes: spec sections 5, 7, 8.1, 8.3 and the schemas from Tasks 5–6.
- Produces: the instruction docs agents read. `AGENTS.md.template` tells any tool to: run `wf status` and `wf next` first; follow the stage doc named by the next action; stop and raise rather than guess; never edit protected paths; ask every question with options, a recommendation, a free-text option and "help me decide".

- [ ] **Step 1:** Write `stages/01-vision.md` with steps V1–V8, the exit-gate checklist, the file list and the light-mode definition exactly as in spec section 8.1; `stages/03-plan.md` with P0–P4, the decision model (tiers, mandatory major floor, decision brief), the architecture method P2a–P2h and the rules in spec section 8.3; `stages/change-flow.md` with C1–C10 from the vision change flow and the CR record fields.
- [ ] **Step 2:** Write the five templates so each front matter block validates against its schema when placeholders are replaced with real values (use `D-000`, `V-000`, `P-000`, `AP-000` style example IDs inside HTML comments, not in the front matter, and keep the templates out of the scanned directories).
- [ ] **Step 3:** Write `AGENTS.md.template` (under 80 lines) with the rules above and the principle "nothing new without an approved decision".
- [ ] **Step 4:** Verify each template: copy it to a temp folder under `docs/`, fill the required fields, run `go run ./cmd/wf check --root . --mode local`, expect PASS, then delete the copy. Record in the commit message which templates were verified.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "feat: add vision and plan stage docs, templates and entry file"`

### Task 15: Tiny-vision conformance scenario

**Files:**
- Create: `scenarios/tiny-vision/` (a fixture project: `workflow/roles.yaml`, `workflow/config.yaml`, `docs/shop/orders/vision/vision.md`, expected-output files `expected-next-1.txt` … `expected-next-4.txt`)
- Test: `checker/cli/scenario_test.go`

**Interfaces:**
- Consumes: the whole CLI. This test is the tool-neutral definition of "a tiny vision reaches a blocked gate using only the kit"; each adapter's conformance run later replays the same steps through an AI tool.

- [ ] **Step 1: Write the failing test** — copy the scenario into `t.TempDir()`, then walk four states and assert `wf next` output matches the expected files and exit codes:
  1. vision `draft` with `open_items: [q1, q2]` → `ask_user`.
  2. open items emptied, still `draft` → `run_roles`.
  3. status changed to `approved` with no approval record → `wf check` exits `1` with `approval.invalid`.
  4. an `approval-record` added whose commit is verified through a fake `GitRunner` installed by replacing `engine.NewGit` for the test (restore it with `t.Cleanup`), returning `G` plus the role's fingerprint → `wf check` exits `0`, and `wf next` returns `run_roles` for `plan-author`.
- [ ] **Step 2:** Run `go test ./checker/cli/ -run TestTinyVisionScenario -v`. Expected: FAIL.
- [ ] **Step 3:** Build the fixture files; production code keeps the default `engine.NewGit` that returns `ExecGit`.
- [ ] **Step 4:** Run `go test ./...`. Expected: PASS.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "test: add tiny-vision conformance scenario"`

### Task 16: CI on three operating systems and self-hosting

**Files:**
- Create: `.github/workflows/ci.yml`
- Modify: `README.md` (how to build, run, and the owner-only steps)

**Interfaces:**
- Produces: a workflow named `ci` that, on every push and pull request, runs on `windows-latest`, `ubuntu-latest`, `macos-latest`: `go vet ./...`, `go test ./...`, `go build -o wf ./cmd/wf` (`wf.exe` on Windows), then `./wf check --root . --mode ci --base origin/main`, and uploads the binary as an artifact named `wf-<os>`.

- [ ] **Step 1:** Write the workflow with `actions/checkout` (full history, `fetch-depth: 0`) and `actions/setup-go` using the Go version from `go.mod`; no step may rely on a Unix shell on Windows (use `shell: bash` only for steps that run Git Bash on all three).
- [ ] **Step 2:** Run locally: `go vet ./... && go test ./... && go run ./cmd/wf check --root . --mode local`. Expected: all pass.
- [ ] **Step 3:** In `README.md`, list the owner-only steps: create the GitHub repository, push, enable branch protection requiring the `ci` check and signed commits, create the signing key and fill `workflow/roles.yaml` with its fingerprint, and sign the approval of the six seeded decisions. State plainly that the plan cannot do these.
- [ ] **Step 4:** After the owner pushes, confirm all three `ci` jobs are green. If any fails, fix the cause (do not weaken a rule) and record the fix as a decision if it changes a rule.
- [ ] **Step 5: Commit** — `git add -A && git commit -m "ci: build, test and self-check on three operating systems"`

---

## Later phases (outlines, gated on pilot results)

Each is planned in detail only after the previous phase has run on the pilot project, as the spec's build order requires.

1. **Phase 1 — Requirements and test design:** stage docs, schemas (`requirement`, `contract`, `test-record`), EARS smell check, coverage matrix, locked-test rules, oracle rule.
2. **Phase 2 — Contracts and risk review:** contract stage, API/DB standards, risk register, threat-model checks, flow-list derivation.
3. **Phase 3 — Tasks, readiness gate, implementation:** task schema and scope guard, preflight, readiness report, header/tag checks and locking, coverage linkage.
4. **Phase 4 — Verify and sync:** evidence packs with CI provenance, release risk statement, outcome review.
5. **Phase 5 — Adapters and conformance:** Claude Code and Codex CLI first, then Gemini CLI and Cursor/Copilot; compatibility matrix; role evals.
6. **Phase 6 — Distribution and upgrade:** `init`, `approve` helper, signed checker releases with published hash, pinned CI copy, `upgrade` with dry-run report, shadow-mode rules, content-hash cache, scheduled audit job.
7. **Phase 7 — Catalogs:** area guides, quality checklist, the web-service software-type profile, pattern catalog; remaining profiles as stubs.

**Owner inputs still needed:** the pilot project idea (before the pilot starts) and the "acceptable effort per stage" threshold (first task of Phase 1).
