package graph

import (
	"slices"
)

type Limits struct {
	Hops   int
	Nodes  int
	Fanout int
}

type Path struct {
	Nodes []NodeKey `json:"nodes"`
	Edges []Edge    `json:"edges"`
}

type Reached struct {
	Key      NodeKey `json:"key"`
	Distance int     `json:"distance"`
	Path     Path    `json:"path"`
}

type Impact struct {
	Origin    NodeKey          `json:"origin"`
	Reached   []Reached        `json:"reached"`
	Counts    map[NodeKind]int `json:"counts"`
	Truncated bool             `json:"truncated"`
}

type Subgraph struct {
	Nodes     []Node `json:"nodes"`
	Edges     []Edge `json:"edges"`
	Truncated bool   `json:"truncated"`
}

// physical edges carry the effect of a fault. Vendors work across the whole
// portfolio, so following them would connect everything to everything.
var physical = []EdgeKind{PartOf, On, For, Signs}

// BlastRadius finds what a node affects, nearest first, with the shortest path
// that proves each one.
func (v View) BlastRadius(from NodeKey, l Limits) (Impact, error) {
	reached, truncated, err := v.breadthFirst(from, l, func(k NodeKey) []Edge {
		if k == from && k.Kind == Vendor {
			return v.touching(k, Serves)
		}

		return v.touching(k, physical...)
	})
	if err != nil {
		return Impact{}, err
	}

	impact := Impact{Origin: from, Reached: reached[1:], Counts: map[NodeKind]int{}, Truncated: truncated}
	for _, r := range impact.Reached {
		impact.Counts[r.Key.Kind]++
	}

	return impact, nil
}

// Neighborhood returns the nodes around from and every active edge among them.
// It includes vendors but doesn't continue through them.
func (v View) Neighborhood(from NodeKey, l Limits) (Subgraph, error) {
	reached, truncated, err := v.breadthFirst(from, l, func(k NodeKey) []Edge {
		if k != from && k.Kind == Vendor {
			return nil
		}

		return v.touching(k)
	})
	if err != nil {
		return Subgraph{}, err
	}

	sub := Subgraph{Nodes: []Node{}, Edges: []Edge{}, Truncated: truncated}
	included := make(map[NodeKey]bool, len(reached))
	for _, r := range reached {
		node, _ := v.Node(r.Key)
		sub.Nodes = append(sub.Nodes, node)
		included[r.Key] = true
	}
	for _, r := range reached {
		for edge := range v.Out(r.Key) {
			if included[edge.To] {
				sub.Edges = append(sub.Edges, edge)
			}
		}
	}

	return sub, nil
}

func (v View) breadthFirst(from NodeKey, l Limits, next func(NodeKey) []Edge) ([]Reached, bool, error) {
	if !v.visible(from) {
		return nil, false, ErrNodeNotFound
	}

	reached := []Reached{{Key: from, Path: Path{Nodes: []NodeKey{from}, Edges: []Edge{}}}}
	seen := map[NodeKey]bool{from: true}
	truncated := false
	for i := 0; i < len(reached); i++ {
		current := reached[i]
		if current.Distance == l.Hops {
			continue
		}

		followed := 0
		for _, edge := range next(current.Key) {
			neighbor := edge.other(current.Key)
			if seen[neighbor] {
				continue
			}
			if followed == l.Fanout || len(reached) == l.Nodes {
				truncated = true
				break
			}
			seen[neighbor] = true
			followed++
			reached = append(reached, Reached{
				Key:      neighbor,
				Distance: current.Distance + 1,
				Path: Path{
					Nodes: append(slices.Clone(current.Path.Nodes), neighbor),
					Edges: append(slices.Clone(current.Path.Edges), edge),
				},
			})
		}
	}

	return reached, truncated, nil
}

// Reachable lists the nodes within l.Hops of from over physical edges, in
// depth-first order. It ignores the node and fan-out limits.
func (v View) Reachable(from NodeKey, l Limits) ([]NodeKey, error) {
	if !v.visible(from) {
		return nil, ErrNodeNotFound
	}

	var order []NodeKey
	depths := map[NodeKey]int{}
	var visit func(k NodeKey, depth int)
	visit = func(k NodeKey, depth int) {
		// A shorter way to a node may reach further than the first one did...
		previous, seen := depths[k]
		if seen && previous <= depth {
			return
		}
		depths[k] = depth
		if !seen {
			order = append(order, k)
		}
		if depth == l.Hops {
			return
		}
		for _, edge := range v.touching(k, physical...) {
			visit(edge.other(k), depth+1)
		}
	}
	visit(from, 0)

	return order[1:], nil
}
