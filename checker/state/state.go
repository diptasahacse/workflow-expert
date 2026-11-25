// Package state derives where each vision stands from the documents and computes the next allowed action.
package state

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	kit "workflowkit"
	"workflowkit/checker/doc"
	"workflowkit/checker/graph"
)

// Action kinds.
const (
	KindAskUser  = "ask_user"
	KindRunRoles = "run_roles"
	KindApprove  = "approve"
	KindBlocked  = "blocked"
	KindNone     = "none"
)

const (
	statusDraft      = "draft"
	statusApproved   = "approved"
	statusSuperseded = "superseded"
	statusAbandoned  = "abandoned"
	stageVision      = "vision"
	stagePlan        = "plan"
)

// StageRoles lists the roles that author a stage and the roles that review it.
type StageRoles struct {
	Author    []string `yaml:"author"`
	Reviewers []string `yaml:"reviewers"`
}

// RolesTable maps stage name, then size (full or light), to its roles.
type RolesTable map[string]map[string]StageRoles

// LoadRolesTable parses the roles table embedded in the binary.
func LoadRolesTable() (RolesTable, error) {
	var t RolesTable
	if err := yaml.Unmarshal(kit.RolesTable, &t); err != nil {
		return nil, fmt.Errorf("roles table: %w", err)
	}
	return t, nil
}

// VisionState is where one vision stands, derived from the documents.
type VisionState struct {
	ID, Status, Size string
	OpenItems        int
	Approved         bool
	HasPlan          bool
	PlanID           string
	PlanApproved     bool
	PlanNeedsReview  int
}

// State is the derived state of the whole project.
type State struct {
	Visions []VisionState
}

func isSchema(d doc.Doc, prefix string) bool {
	return strings.HasPrefix(d.String("schema"), prefix)
}

// Derive computes the state from the document graph and the set of ids whose
// approval record is verified. A nil approvedIDs means nothing is approved.
func Derive(g *graph.Graph, approvedIDs map[string]bool) State {
	var visions, plans []doc.Doc
	for _, d := range g.Docs() {
		switch {
		case isSchema(d, "vision@"):
			visions = append(visions, d)
		case isSchema(d, "plan@"):
			plans = append(plans, d)
		}
	}
	byID := func(l []doc.Doc) {
		sort.SliceStable(l, func(i, j int) bool { return l[i].String("id") < l[j].String("id") })
	}
	byID(visions)
	byID(plans)

	review := map[string]bool{}
	for _, id := range g.NeedsReview() {
		review[id] = true
	}

	var s State
	for _, v := range visions {
		id := v.String("id")
		vs := VisionState{
			ID:        id,
			Status:    v.String("status"),
			Size:      v.String("size"),
			OpenItems: len(v.Strings("open_items")),
			Approved:  approvedIDs[id],
		}
		for _, p := range plans {
			if st := p.String("status"); p.String("vision") != id || st == statusSuperseded || st == statusAbandoned {
				continue
			}
			vs.HasPlan, vs.PlanID = true, p.String("id")
			vs.PlanApproved = approvedIDs[vs.PlanID]
			for _, dec := range p.Strings("decisions") {
				if review[dec] {
					vs.PlanNeedsReview++
				}
			}
			break
		}
		s.Visions = append(s.Visions, vs)
	}
	return s
}

// Text renders the status output, one line per vision.
func (s State) Text() string {
	if len(s.Visions) == 0 {
		return "no visions"
	}
	lines := make([]string, len(s.Visions))
	for i, v := range s.Visions {
		size := v.Size
		if size == "" {
			size = "-"
		}
		lines[i] = fmt.Sprintf("%s %s size=%s open_items=%d approved=%t plan=%t",
			v.ID, v.Status, size, v.OpenItems, v.Approved, v.HasPlan)
	}
	return strings.Join(lines, "\n")
}

// Action is the next allowed step for a vision.
type Action struct {
	Kind   string
	Doc    string
	Roles  []string
	Reason string
}

// Line renders the action as one deterministic line.
func (a Action) Line() string {
	doc, roles := a.Doc, strings.Join(a.Roles, ",")
	if doc == "" {
		doc = "-"
	}
	if roles == "" {
		roles = "-"
	}
	return fmt.Sprintf("kind=%s doc=%s roles=%s reason=%s", a.Kind, doc, roles, a.Reason)
}

// lookup finds the roles for a stage and size; an unknown size counts as full.
func lookup(t RolesTable, stage, size string) (StageRoles, string, bool) {
	if size != "full" && size != "light" {
		size = "full"
	}
	r, ok := t[stage][size]
	return r, size, ok
}

func clone(l []string) []string {
	if len(l) == 0 {
		return nil
	}
	return append([]string(nil), l...)
}

// Next computes the next allowed action for one vision.
func Next(v VisionState, table RolesTable) Action {
	missing := func(stage, size string) Action {
		return Action{Kind: KindBlocked, Doc: v.ID,
			Reason: fmt.Sprintf("roles table has no entry for stage %s, size %s", stage, size)}
	}
	switch v.Status {
	case statusAbandoned, statusSuperseded:
		return Action{Kind: KindNone, Reason: "vision is " + v.Status}
	case statusDraft:
		if v.OpenItems > 0 {
			return Action{Kind: KindAskUser, Doc: v.ID,
				Reason: fmt.Sprintf("vision has %d open items to resolve with the user", v.OpenItems)}
		}
		r, size, ok := lookup(table, stageVision, v.Size)
		if !ok {
			return missing(stageVision, size)
		}
		if len(r.Reviewers) == 0 {
			return Action{Kind: KindApprove, Doc: v.ID,
				Reason: "vision draft has no open items and no reviewers are required; ready for approval"}
		}
		return Action{Kind: KindRunRoles, Doc: v.ID, Roles: clone(r.Reviewers),
			Reason: "vision draft has no open items; run its reviewers"}
	case statusApproved:
	default:
		return Action{Kind: KindBlocked, Doc: v.ID, Reason: fmt.Sprintf("vision has unknown status %q", v.Status)}
	}

	if !v.Approved {
		return Action{Kind: KindBlocked, Doc: v.ID,
			Reason: "vision status is approved but its approval record is not verified"}
	}
	pr, size, ok := lookup(table, stagePlan, v.Size)
	if !ok {
		return missing(stagePlan, size)
	}
	switch {
	case !v.HasPlan:
		return Action{Kind: KindRunRoles, Doc: v.ID, Roles: clone(pr.Author),
			Reason: "vision is approved and has no plan; write the plan"}
	case v.PlanNeedsReview > 0:
		return Action{Kind: KindAskUser, Doc: v.PlanID,
			Reason: fmt.Sprintf("%d plan decisions need review", v.PlanNeedsReview)}
	case !v.PlanApproved:
		return Action{Kind: KindApprove, Doc: v.PlanID, Roles: clone(pr.Reviewers),
			Reason: "plan is not approved; its reviewers must have reported before approval"}
	}
	return Action{Kind: KindNone, Doc: v.ID, Reason: "vision and plan are approved"}
}

// NextAll returns one action per vision, in order.
func NextAll(s State, table RolesTable) []Action {
	if len(s.Visions) == 0 {
		return []Action{{Kind: KindRunRoles, Roles: []string{"interviewer"},
			Reason: "no visions; start a vision interview (stage doc 01-vision, step V1)"}}
	}
	out := make([]Action, len(s.Visions))
	for i, v := range s.Visions {
		out[i] = Next(v, table)
	}
	return out
}
