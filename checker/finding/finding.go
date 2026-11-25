// Package finding defines the findings and report types shared by all checks.
package finding

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Severity is how serious a finding is.
type Severity string

const (
	SevError Severity = "error"
	SevWarn  Severity = "warn"
)

// NextAction says what to do about a finding. There is deliberately no waiver.
type NextAction string

const (
	FixHere        NextAction = "fix_here"
	UpstreamIssue  NextAction = "upstream_issue"
	DecisionNeeded NextAction = "decision_needed"
)

// Finding is one rule violation.
type Finding struct {
	RuleID     string     `json:"rule_id"`
	Severity   Severity   `json:"severity"`
	Location   string     `json:"location"`
	Message    string     `json:"message"`
	Enforces   string     `json:"enforces"`
	NextAction NextAction `json:"next_action"`
}

// Report is the result of one checker run.
type Report struct {
	Mode        string    `json:"mode"`
	Findings    []Finding `json:"findings"`
	NotVerified []string  `json:"not_verified"`
}

// ExitCode returns 1 if any finding has severity error, else 0.
// The checker-error code (2) is decided by the CLI, not here.
func (r Report) ExitCode() int {
	for _, f := range r.Findings {
		if f.Severity == SevError {
			return 1
		}
	}
	return 0
}

// JSON renders the report as indented JSON without escaping non-ASCII or HTML.
func (r Report) JSON() ([]byte, error) {
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	if r.NotVerified == nil {
		r.NotVerified = []string{}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Summary renders a short human-readable summary.
func (r Report) Summary() string {
	var b strings.Builder
	if len(r.Findings) == 0 {
		b.WriteString("no findings\n")
	} else {
		var errs, warns int
		for _, f := range r.Findings {
			switch f.Severity {
			case SevError:
				errs++
			case SevWarn:
				warns++
			}
		}
		fmt.Fprintf(&b, "error: %d, warn: %d\n", errs, warns)
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "%s %s: %s\n", f.RuleID, f.Location, f.Message)
		}
	}
	if len(r.NotVerified) > 0 {
		b.WriteString("Not verified by machine:\n")
		for _, n := range r.NotVerified {
			fmt.Fprintf(&b, "- %s\n", n)
		}
	}
	return b.String()
}
