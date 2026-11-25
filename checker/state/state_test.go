package state

import (
	"reflect"
	"strings"
	"testing"

	"workflowkit/checker/doc"
	"workflowkit/checker/graph"
)

func table(t *testing.T) RolesTable {
	t.Helper()
	rt, err := LoadRolesTable()
	if err != nil {
		t.Fatal(err)
	}
	return rt
}

func TestLoadRolesTable(t *testing.T) {
	rt := table(t)
	want := RolesTable{
		"vision": {
			"full":  {Author: []string{"interviewer"}, Reviewers: []string{"vision-reviewer-architecture", "impact-analyst"}},
			"light": {Author: []string{"interviewer"}, Reviewers: []string{}},
		},
		"plan": {
			"full":  {Author: []string{"plan-author"}, Reviewers: []string{"plan-adversary"}},
			"light": {Author: []string{"plan-author"}, Reviewers: []string{"plan-adversary"}},
		},
	}
	if !reflect.DeepEqual(rt, want) {
		t.Fatalf("%#v", rt)
	}
}

func TestNextTable(t *testing.T) {
	approvedV := VisionState{ID: "V-1", Status: "approved", Size: "full", Approved: true}
	withPlan := func(mod func(*VisionState)) VisionState {
		v := approvedV
		v.HasPlan, v.PlanID = true, "P-1"
		mod(&v)
		return v
	}
	fullReviewers := []string{"vision-reviewer-architecture", "impact-analyst"}
	cases := []struct {
		name  string
		v     VisionState
		table RolesTable
		want  Action
	}{
		{"a abandoned", VisionState{ID: "V-1", Status: "abandoned"}, nil, Action{Kind: "none", Reason: "vision is abandoned"}},
		{"a superseded", VisionState{ID: "V-1", Status: "superseded"}, nil, Action{Kind: "none", Reason: "vision is superseded"}},
		{"b open items", VisionState{ID: "V-1", Status: "draft", Size: "full", OpenItems: 2}, nil,
			Action{Kind: "ask_user", Doc: "V-1", Reason: "vision has 2 open items to resolve with the user"}},
		{"c full reviewers", VisionState{ID: "V-1", Status: "draft", Size: "full"}, nil,
			Action{Kind: "run_roles", Doc: "V-1", Roles: fullReviewers, Reason: "vision draft has no open items; run its reviewers"}},
		{"c light approve", VisionState{ID: "V-1", Status: "draft", Size: "light"}, nil,
			Action{Kind: "approve", Doc: "V-1", Reason: "vision draft has no open items and no reviewers are required; ready for approval"}},
		{"c unknown size is full", VisionState{ID: "V-1", Status: "draft", Size: "huge"}, nil,
			Action{Kind: "run_roles", Doc: "V-1", Roles: fullReviewers, Reason: "vision draft has no open items; run its reviewers"}},
		{"c empty size is full", VisionState{ID: "V-1", Status: "draft"}, nil,
			Action{Kind: "run_roles", Doc: "V-1", Roles: fullReviewers, Reason: "vision draft has no open items; run its reviewers"}},
		{"d unverified approval", VisionState{ID: "V-1", Status: "approved", Size: "full"}, nil,
			Action{Kind: "blocked", Doc: "V-1", Reason: "vision status is approved but its approval record is not verified"}},
		{"e no plan", approvedV, nil,
			Action{Kind: "run_roles", Doc: "V-1", Roles: []string{"plan-author"}, Reason: "vision is approved and has no plan; write the plan"}},
		{"f plan needs review", withPlan(func(v *VisionState) { v.PlanNeedsReview = 1 }), nil,
			Action{Kind: "ask_user", Doc: "P-1", Reason: "1 plan decisions need review"}},
		{"g plan not approved", withPlan(func(v *VisionState) {}), nil,
			Action{Kind: "approve", Doc: "P-1", Roles: []string{"plan-adversary"}, Reason: "plan is not approved; its reviewers must have reported before approval"}},
		{"h all approved", withPlan(func(v *VisionState) { v.PlanApproved = true }), nil,
			Action{Kind: "none", Doc: "V-1", Reason: "vision and plan are approved"}},
		{"missing vision entry", VisionState{ID: "V-1", Status: "draft", Size: "full"}, RolesTable{},
			Action{Kind: "blocked", Doc: "V-1", Reason: "roles table has no entry for stage vision, size full"}},
		{"missing plan entry", approvedV, RolesTable{"vision": {}},
			Action{Kind: "blocked", Doc: "V-1", Reason: "roles table has no entry for stage plan, size full"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rt := c.table
			if rt == nil {
				rt = table(t)
			}
			if got := Next(c.v, rt); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %#v want %#v", got, c.want)
			}
		})
	}
}

func TestFullAndLightPickDifferentRoles(t *testing.T) {
	rt := table(t)
	full := Next(VisionState{ID: "V-1", Status: "draft", Size: "full"}, rt)
	if full.Kind != "run_roles" || strings.Join(full.Roles, ",") != "vision-reviewer-architecture,impact-analyst" {
		t.Fatalf("%#v", full)
	}
	light := Next(VisionState{ID: "V-2", Status: "draft", Size: "light"}, rt)
	if light.Kind != "approve" || len(light.Roles) != 0 {
		t.Fatalf("%#v", light)
	}
}

func TestStatusOfEmptyProject(t *testing.T) {
	if got := (State{}).Text(); got != "no visions" {
		t.Fatalf("%q", got)
	}
}

func TestStatusText(t *testing.T) {
	s := State{Visions: []VisionState{
		{ID: "V-1", Status: "approved", Size: "full", OpenItems: 0, Approved: true, HasPlan: true},
		{ID: "V-2", Status: "draft", OpenItems: 3},
	}}
	want := "V-1 approved size=full open_items=0 approved=true plan=true\n" +
		"V-2 draft size=- open_items=3 approved=false plan=false"
	if got := s.Text(); got != want {
		t.Fatalf("%q", got)
	}
}

func TestNextAllEmpty(t *testing.T) {
	got := NextAll(State{}, table(t))
	want := []Action{{Kind: "run_roles", Doc: "", Roles: []string{"interviewer"}, Reason: "no visions; start a vision interview (stage doc 01-vision, step V1)"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%#v", got)
	}
}

func TestNextAllOnePerVision(t *testing.T) {
	s := State{Visions: []VisionState{{ID: "V-1", Status: "abandoned"}, {ID: "V-2", Status: "draft", OpenItems: 1}}}
	got := NextAll(s, table(t))
	if len(got) != 2 || got[0].Kind != "none" || got[1].Kind != "ask_user" {
		t.Fatalf("%#v", got)
	}
}

func TestActionLine(t *testing.T) {
	cases := []struct {
		a    Action
		want string
	}{
		{Action{Kind: "none", Reason: "no visions"}, "kind=none doc=- roles=- reason=no visions"},
		{Action{Kind: "run_roles", Doc: "V-1", Roles: []string{"a", "b"}, Reason: "go"}, "kind=run_roles doc=V-1 roles=a,b reason=go"},
	}
	for _, c := range cases {
		if got := c.a.Line(); got != c.want {
			t.Errorf("%q != %q", got, c.want)
		}
	}
}

func mkDoc(id, schema, status string, extra map[string]any) doc.Doc {
	f := map[string]any{"id": id, "schema": schema, "status": status}
	for k, v := range extra {
		f[k] = v
	}
	return doc.Doc{Path: "docs/" + id + ".md", Fields: f}
}

func TestDerive(t *testing.T) {
	docs := []doc.Doc{
		mkDoc("V-2", "vision@1", "draft", map[string]any{"size": "light", "open_items": []any{"q1", "q2"}}),
		mkDoc("V-1", "vision@1", "approved", map[string]any{"size": "full"}),
		mkDoc("P-0", "plan@1", "superseded", map[string]any{"vision": "V-1"}),
		mkDoc("P-1", "plan@1", "approved", map[string]any{"vision": "V-1", "decisions": []any{"D-2"}}),
		mkDoc("D-1", "decision@1", "superseded", nil),
		mkDoc("D-2", "decision@1", "approved", map[string]any{"depends_on": []any{"D-1"}}),
	}
	g, _ := graph.Build(docs)
	approved := map[string]bool{"V-1": true, "P-1": true}
	got := Derive(g, approved)
	want := State{Visions: []VisionState{
		{ID: "V-1", Status: "approved", Size: "full", Approved: true, HasPlan: true, PlanID: "P-1", PlanApproved: true, PlanNeedsReview: 1},
		{ID: "V-2", Status: "draft", Size: "light", OpenItems: 2},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v", got)
	}
	if again := Derive(g, approved); !reflect.DeepEqual(got, again) {
		t.Fatal("Derive is not deterministic")
	}
	none := Derive(g, nil)
	if none.Visions[0].Approved || none.Visions[0].PlanApproved {
		t.Fatalf("%#v", none)
	}
}

func TestDeriveIgnoresAbandonedPlanAndEmpty(t *testing.T) {
	g, _ := graph.Build([]doc.Doc{
		mkDoc("V-1", "vision@1", "approved", nil),
		mkDoc("P-1", "plan@1", "abandoned", map[string]any{"vision": "V-1"}),
	})
	if v := Derive(g, nil).Visions[0]; v.HasPlan || v.PlanID != "" {
		t.Fatalf("%#v", v)
	}
	g, _ = graph.Build(nil)
	if got := Derive(g, nil); len(got.Visions) != 0 {
		t.Fatalf("%#v", got)
	}
}
