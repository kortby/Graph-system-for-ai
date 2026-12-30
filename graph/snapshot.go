package graph

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"time"
)

// Snapshot is one version of an organization's graph. It never changes once
// built, so any number of goroutines may read it.
type Snapshot struct {
	OrgID   int64
	Version int64

	nodes map[NodeKey]Node
	keys  []NodeKey
	out   map[NodeKey][]Edge
	in    map[NodeKey][]Edge
	edges int
}

// New builds a snapshot, refusing dangling and duplicate edges.
func New(orgID, version int64, nodes []Node, edges []Edge) (*Snapshot, error) {
	s := &Snapshot{
		OrgID:   orgID,
		Version: version,
		nodes:   make(map[NodeKey]Node, len(nodes)),
		out:     make(map[NodeKey][]Edge),
		in:      make(map[NodeKey][]Edge),
		edges:   len(edges),
	}
	for _, node := range nodes {
		if _, ok := s.nodes[node.Key]; ok {
			return nil, fmt.Errorf("graph: duplicate node %s", node.Key)
		}
		s.nodes[node.Key] = node
		s.keys = append(s.keys, node.Key)
	}
	slices.SortFunc(s.keys, compareKeys)

	type identity struct {
		kind     EdgeKind
		from, to NodeKey
		at       int64
	}
	seen := make(map[identity]bool, len(edges))
	for _, edge := range edges {
		for _, end := range []NodeKey{edge.From, edge.To} {
			if _, ok := s.nodes[end]; !ok {
				return nil, fmt.Errorf("graph: dangling %s edge: no node %s", edge.Kind, end)
			}
		}
		id := identity{edge.Kind, edge.From, edge.To, edge.At.UnixMicro()}
		if seen[id] {
			return nil, fmt.Errorf("graph: duplicate %s edge from %s to %s", edge.Kind, edge.From, edge.To)
		}
		seen[id] = true
		s.out[edge.From] = append(s.out[edge.From], edge)
		s.in[edge.To] = append(s.in[edge.To], edge)
	}

	// Newest first, so a fan-out limit keeps the most recent edges...
	for _, adjacency := range []map[NodeKey][]Edge{s.out, s.in} {
		for _, list := range adjacency {
			slices.SortFunc(list, func(a, b Edge) int {
				return cmp.Or(b.At.Compare(a.At), cmp.Compare(a.Kind, b.Kind), compareKeys(a.From, b.From), compareKeys(a.To, b.To))
			})
		}
	}

	return s, nil
}

// At returns the graph as it was at t. Every algorithm is a method of View, so
// none can read past t.
func (s *Snapshot) At(t time.Time) View { return View{s: s, t: t.UTC()} }

type View struct {
	s *Snapshot
	t time.Time
}

func (v View) Time() time.Time { return v.t }

func (v View) Version() int64 { return v.s.Version }

func (v View) Node(k NodeKey) (Node, bool) {
	node, ok := v.s.nodes[k]
	if !ok || node.At.After(v.t) {
		return Node{}, false
	}
	if node.Ticket != nil {
		node.Ticket = new(node.Ticket.asOf(v.t))
	}

	return node, true
}

// Nodes yields the visible nodes in key order, optionally of certain kinds.
func (v View) Nodes(kinds ...NodeKind) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for _, key := range v.s.keys {
			if len(kinds) > 0 && !slices.Contains(kinds, key.Kind) {
				continue
			}
			if node, ok := v.Node(key); ok && !yield(node) {
				return
			}
		}
	}
}

// Out yields the active edges that leave k, newest first.
func (v View) Out(k NodeKey, kinds ...EdgeKind) iter.Seq[Edge] {
	return v.active(v.s.out[k], kinds)
}

// In yields the active edges that enter k, newest first.
func (v View) In(k NodeKey, kinds ...EdgeKind) iter.Seq[Edge] {
	return v.active(v.s.in[k], kinds)
}

func (v View) active(edges []Edge, kinds []EdgeKind) iter.Seq[Edge] {
	return func(yield func(Edge) bool) {
		for _, edge := range edges {
			if len(kinds) > 0 && !slices.Contains(kinds, edge.Kind) {
				continue
			}
			if edge.activeAt(v.t) && v.visible(edge.From) && v.visible(edge.To) && !yield(v.mask(edge)) {
				return
			}
		}
	}
}

// touching yields the active edges at either end of k, newest first.
func (v View) touching(k NodeKey, kinds ...EdgeKind) []Edge {
	edges := slices.AppendSeq(slices.Collect(v.Out(k, kinds...)), v.In(k, kinds...))
	slices.SortStableFunc(edges, func(a, b Edge) int { return b.At.Compare(a.At) })

	return edges
}

// started yields k's incoming edges that began by the view's time, even those
// that have ended since.
func (v View) started(k NodeKey, kind EdgeKind) iter.Seq[Edge] {
	return func(yield func(Edge) bool) {
		for _, edge := range v.s.in[k] {
			if edge.Kind == kind && !edge.At.After(v.t) && !yield(edge) {
				return
			}
		}
	}
}

// mask hides an end that hasn't come yet, since a replay can't know about it.
func (v View) mask(edge Edge) Edge {
	if edge.Ended != nil && edge.Ended.After(v.t) {
		edge.Ended = nil
	}

	return edge
}

func (v View) visible(k NodeKey) bool {
	node, ok := v.s.nodes[k]

	return ok && !node.At.After(v.t)
}

// target returns the node at the far end of k's one edge of a kind.
func (v View) target(k NodeKey, kind EdgeKind) (NodeKey, bool) {
	for edge := range v.Out(k, kind) {
		return edge.To, true
	}

	return NodeKey{}, false
}

type Stats struct {
	Nodes   map[NodeKind]int `json:"nodes"`
	Edges   map[EdgeKind]int `json:"edges"`
	Version int64            `json:"version"`
}

func (v View) Stats() Stats {
	stats := Stats{Nodes: map[NodeKind]int{}, Edges: map[EdgeKind]int{}, Version: v.s.Version}
	for node := range v.Nodes() {
		stats.Nodes[node.Key.Kind]++
		for edge := range v.Out(node.Key) {
			stats.Edges[edge.Kind]++
		}
	}

	return stats
}
