package engine

import (
	"fmt"
	"strings"

	"workflowkit/checker/approval"
	"workflowkit/checker/doc"
	"workflowkit/checker/finding"
	"workflowkit/checker/protect"
)

// NewGit builds the git runner used to verify approvals; tests replace it.
// Run calls it once per run.
var NewGit = func() approval.GitRunner { return approval.ExecGit{} }

func isRecord(d doc.Doc) bool { return strings.HasPrefix(d.String("schema"), "approval-record@") }

func verifyRecord(c *Context, d doc.Doc) approval.Result {
	return approval.Verify(c.Git, c.Root, d.String("commit"), d.String("role"), c.Roles)
}

// checkApprovalValid requires every approved document to be the target of an
// approval record whose commit is signed by a key of the record's role.
func checkApprovalValid(c *Context) []finding.Finding {
	var out []finding.Finding
	for _, d := range c.Docs {
		if isRecord(d) || d.String("status") != "approved" {
			continue
		}
		id := d.String("id")
		reason := "no approval record"
		for _, r := range c.Docs { // c.Docs is sorted by path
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
func checkProtectedPaths(c *Context) []finding.Finding {
	if c.Mode != "precommit" && c.Mode != "ci" {
		return nil
	}
	changed := map[string]bool{}
	for _, p := range c.Changed {
		changed[normPath(p)] = true
	}
	approved := false
	for _, d := range c.Docs {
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
