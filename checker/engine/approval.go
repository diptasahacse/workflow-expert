package engine

import (
	"fmt"
	"path/filepath"
	"strings"

	"workflowkit/checker/approval"
	"workflowkit/checker/doc"
	"workflowkit/checker/finding"
	"workflowkit/checker/graph"
	"workflowkit/checker/protect"
)

// NewGit builds the git runner used to verify approvals; tests replace it.
// Run calls it once per run.
var NewGit = func() approval.GitRunner { return approval.ExecGit{} }

func isRecord(d doc.Doc) bool { return strings.HasPrefix(d.String("schema"), "approval-record@") }

// incompleteRecord is the result for a record missing commit, role or target;
// such a record never verifies (fail closed).
const incompleteRecord approval.Result = "incomplete_record"

func verifyRecord(c *Context, d doc.Doc) approval.Result {
	return verifyRecordWith(c.Git, c.Root, c.Roles, d)
}

// verifyRecordWith is the single record-verification helper shared by the
// approval-valid check and ApprovedIDs.
func verifyRecordWith(g approval.GitRunner, root string, roles approval.Roles, d doc.Doc) approval.Result {
	if d.String("commit") == "" || d.String("role") == "" || d.String("target") == "" {
		return incompleteRecord
	}
	return approval.Verify(g, root, d.String("commit"), d.String("role"), roles)
}

// ApprovedIDs returns the ids of documents that are the target of at least one
// approval record that verifies OK. Roles come from the working tree
// (workflow/roles.yaml; a missing file means no roles). Records are read from
// every document, ignoring the config ignore filter, as approval-valid does.
func ApprovedIDs(root string) (map[string]bool, error) {
	roles, err := approval.LoadRoles(filepath.Join(root, filepath.FromSlash(rolesPath)))
	if err != nil {
		return nil, err
	}
	all, _ := doc.LoadDirsFilter(root, []string{"docs", "roles"}, nil)
	g := NewGit()
	ids := map[string]bool{}
	for _, d := range all {
		if !isRecord(d) {
			continue
		}
		if t := d.String("target"); t != "" && verifyRecordWith(g, root, roles, d) == approval.OK {
			ids[t] = true
		}
	}
	return ids, nil
}

// LoadGraph loads the project documents honoring the config ignore list and
// builds the graph; graph findings are not returned.
func LoadGraph(root string) (*graph.Graph, error) {
	cfg, err := loadConfig(root)
	if err != nil {
		return nil, err
	}
	docs, _ := doc.LoadDirsFilter(root, []string{"docs", "roles"}, ignoreFunc(cfg))
	g, _ := graph.Build(docs)
	return g, nil
}

// checkApprovalValid requires every approved document to be the target of an
// approval record whose commit is signed by a key of the record's role.
func checkApprovalValid(c *Context) []finding.Finding {
	var out []finding.Finding
	for _, d := range c.AllDocs {
		if isRecord(d) || d.String("status") != "approved" {
			continue
		}
		id := d.String("id")
		reason := "no approval record"
		for _, r := range c.AllDocs { // AllDocs is sorted by path
			if !isRecord(r) || id == "" || r.String("target") != id {
				continue
			}
			res := verifyRecord(c, r)
			if res == approval.OK {
				reason = ""
				break
			}
			if reason == "no approval record" {
				reason = fmt.Sprintf("approval record %s (%s) failed verification: %s", r.String("id"), r.Path, res)
			}
		}
		if reason != "" {
			out = append(out, finding.Finding{
				RuleID:   "approval.invalid",
				Severity: finding.SevError,
				Location: d.Path,
				Message:  fmt.Sprintf("document %q has status approved but %s", id, reason),
			})
		}
	}
	return out
}

func normPath(p string) string {
	return strings.ToLower(strings.ReplaceAll(p, `\`, "/"))
}

// checkProtectedPaths requires a verified approval record among the changed
// documents whenever a protected path changes (precommit and ci modes only).
//
// Known Phase 0 gap: a record's signed commit is not yet bound to the content
// it approves; any record that verifies OK unlocks all protected paths in the
// change (planned content digest in approval-record).
func checkProtectedPaths(c *Context) []finding.Finding {
	if c.Mode != "precommit" && c.Mode != "ci" {
		return nil
	}
	if c.Changed == nil {
		return []finding.Finding{{
			RuleID:     "protect.unknown-changes",
			Severity:   finding.SevError,
			Location:   patternsPath,
			NextAction: finding.FixHere,
			Message:    "the changed-file list was not provided, so protected paths could not be evaluated",
		}}
	}
	changed := map[string]bool{}
	for _, p := range c.Changed {
		changed[normPath(p)] = true
	}
	approved := false
	for _, d := range c.AllDocs {
		if isRecord(d) && changed[normPath(d.Path)] && verifyRecord(c, d) == approval.OK {
			approved = true
			break
		}
	}
	var out []finding.Finding
	for _, p := range c.Changed {
		for _, pat := range c.Patterns {
			if !protect.Matches(p, pat) {
				continue
			}
			if !approved {
				out = append(out, finding.Finding{
					RuleID:   "protect.changed",
					Severity: finding.SevError,
					Location: p,
					Message:  fmt.Sprintf("protected path %q (pattern %q) changed without a verified approval record in the same change", p, pat),
				})
			}
			break
		}
	}
	return out
}
