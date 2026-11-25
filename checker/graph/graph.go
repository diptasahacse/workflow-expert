// Package graph indexes documents by id and checks the references between them.
package graph

import (
	"fmt"
	"sort"
	"strings"

	"workflowkit/checker/doc"
	"workflowkit/checker/finding"
)

const (
	statusSuperseded = "superseded"
	enforcesIDs      = "IDs are stable and unique; every reference resolves"
	enforcesAcyclic  = "Decisions declare dependencies without circularity"
	enforcesReview   = "Superseding a decision marks its dependents as needing review"
)

// listRefs are reference fields holding a list of ids; singleRefs hold one id.
var (
	listRefs   = []string{"depends_on", "supersedes", "drivers", "assumptions", "decisions"}
	singleRefs = []string{"vision", "target"}
)

// Graph is an index of documents by id.
type Graph struct {
	byID  map[string]doc.Doc
	deps  map[string][]string // depends_on edges between known ids, sorted, deduplicated
	stale []string
	docs  []doc.Doc // every document with an id, sorted by path
}

// Get returns the first document for id in sorted-path order.
func (g *Graph) Get(id string) (doc.Doc, bool) {
	d, ok := g.byID[id]
	return d, ok
}

// Docs returns a copy of every document that has an id, sorted by path.
func (g *Graph) Docs() []doc.Doc { return append([]doc.Doc(nil), g.docs...) }

// NeedsReview returns the sorted ids of non-superseded documents that depend on a superseded document.
func (g *Graph) NeedsReview() []string { return g.stale }

type ref struct{ field, id string }

func refsOf(d doc.Doc) []ref {
	var out []ref
	for _, f := range listRefs {
		for _, id := range d.Strings(f) {
			out = append(out, ref{f, id})
		}
	}
	for _, f := range singleRefs {
		out = append(out, ref{f, d.String(f)})
	}
	return out
}

// Build indexes docs by their id field and reports reference problems.
func Build(docs []doc.Doc) (*Graph, []finding.Finding) {
	sorted := make([]doc.Doc, 0, len(docs))
	for _, d := range docs {
		if d.String("id") != "" {
			sorted = append(sorted, d)
		}
	}
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })

	g := &Graph{byID: map[string]doc.Doc{}, deps: map[string][]string{}, stale: []string{}, docs: sorted}
	paths := map[string][]string{}
	var ids []string
	for _, d := range sorted {
		id := d.String("id")
		if _, dup := g.byID[id]; !dup {
			g.byID[id] = d
			ids = append(ids, id)
		}
		paths[id] = append(paths[id], d.Path)
	}
	sort.Strings(ids)

	var out []finding.Finding
	for _, id := range ids {
		if p := paths[id]; len(p) > 1 {
			out = append(out, finding.Finding{
				RuleID: "graph.duplicate-id", Severity: finding.SevError, Location: p[0],
				Message:    fmt.Sprintf("id %s is declared in %d documents: %s", id, len(p), strings.Join(p, ", ")),
				Enforces:   enforcesIDs,
				NextAction: finding.FixHere,
			})
		}
	}

	for _, d := range sorted {
		seen := map[ref]bool{}
		for _, r := range refsOf(d) {
			if r.id == "" || seen[r] {
				continue
			}
			seen[r] = true
			if _, ok := g.byID[r.id]; !ok {
				out = append(out, finding.Finding{
					RuleID: "graph.dangling-ref", Severity: finding.SevError, Location: d.Path,
					Message:    fmt.Sprintf("%s references %s in field %s, but no document has that id", d.String("id"), r.id, r.field),
					Enforces:   enforcesIDs,
					NextAction: finding.FixHere,
				})
			}
		}
	}

	for _, id := range ids {
		set := map[string]bool{}
		for _, t := range g.byID[id].Strings("depends_on") {
			if _, ok := g.byID[t]; ok {
				set[t] = true
			}
		}
		l := make([]string, 0, len(set))
		for t := range set {
			l = append(l, t)
		}
		sort.Strings(l)
		g.deps[id] = l
	}

	out = append(out, g.cycles()...)

	for _, id := range ids {
		d := g.byID[id]
		if d.String("status") == statusSuperseded {
			continue
		}
		var hit []string
		for _, t := range g.deps[id] {
			if g.byID[t].String("status") == statusSuperseded {
				hit = append(hit, t)
			}
		}
		if len(hit) == 0 {
			continue
		}
		g.stale = append(g.stale, id)
		out = append(out, finding.Finding{
			RuleID: "graph.superseded-dependency", Severity: finding.SevWarn, Location: d.Path,
			Message:    fmt.Sprintf("%s depends on superseded %s; review it", id, strings.Join(hit, ", ")),
			Enforces:   enforcesReview,
			NextAction: finding.DecisionNeeded,
		})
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
	return g, out
}

// cycles reports one finding per strongly connected component of depends_on
// that contains a cycle, using an iterative Tarjan so deep chains are safe.
func (g *Graph) cycles() []finding.Finding {
	ids := make([]string, 0, len(g.byID))
	for id := range g.byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	index := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	next := 0
	var out []finding.Finding

	type frame struct {
		id string
		i  int
	}
	for _, root := range ids {
		if _, seen := index[root]; seen {
			continue
		}
		index[root], low[root] = next, next
		next++
		stack = append(stack, root)
		onStack[root] = true
		work := []frame{{root, 0}}
		for len(work) > 0 {
			f := &work[len(work)-1]
			if f.i < len(g.deps[f.id]) {
				w := g.deps[f.id][f.i]
				f.i++
				if _, seen := index[w]; !seen {
					index[w], low[w] = next, next
					next++
					stack = append(stack, w)
					onStack[w] = true
					work = append(work, frame{w, 0})
				} else if onStack[w] && index[w] < low[f.id] {
					low[f.id] = index[w]
				}
				continue
			}
			v := f.id
			work = work[:len(work)-1]
			if len(work) > 0 {
				if p := work[len(work)-1].id; low[v] < low[p] {
					low[p] = low[v]
				}
			}
			if low[v] != index[v] {
				continue
			}
			var comp []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				if w == v {
					break
				}
			}
			if fnd, ok := g.cycleFinding(comp); ok {
				out = append(out, fnd)
			}
		}
	}
	return out
}

func (g *Graph) cycleFinding(comp []string) (finding.Finding, bool) {
	sort.Strings(comp)
	start := comp[0]
	in := map[string]bool{}
	for _, c := range comp {
		in[c] = true
	}
	if len(comp) == 1 {
		self := false
		for _, t := range g.deps[start] {
			if t == start {
				self = true
			}
		}
		if !self {
			return finding.Finding{}, false
		}
	}
	// Shortest cycle through start, by breadth-first search with sorted neighbours.
	prev := map[string]string{}
	queue := []string{start}
	var path []string
search:
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, w := range g.deps[v] {
			if !in[w] {
				continue
			}
			if w == start {
				for x := v; ; x = prev[x] {
					path = append([]string{x}, path...)
					if x == start {
						break
					}
				}
				break search
			}
			if _, seen := prev[w]; !seen {
				prev[w] = v
				queue = append(queue, w)
			}
		}
	}
	path = append(path, start)
	return finding.Finding{
		RuleID: "graph.cycle", Severity: finding.SevError, Location: g.byID[start].Path,
		Message:    "circular dependency: " + strings.Join(path, " -> "),
		Enforces:   enforcesAcyclic,
		NextAction: finding.FixHere,
	}, true
}
