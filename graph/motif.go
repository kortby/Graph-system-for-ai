package graph

import (
	"cmp"
	"slices"
	"time"
)

type MotifKind string

const (
	// Recurring is one category returning to a unit during a single lease.
	Recurring MotifKind = "recurring"
	// Cluster is one category spreading across several units of a property.
	Cluster MotifKind = "cluster"
)

type Motif struct {
	Kind     MotifKind `json:"kind"`
	Category string    `json:"category"`
	Shared   []NodeKey `json:"shared"`
	Tickets  []NodeKey `json:"tickets"`
	From     time.Time `json:"from"`
	To       time.Time `json:"to"`
}

type MotifRules struct {
	RecurringWindow time.Duration
	RecurringMin    int
	ClusterWindow   time.Duration
	ClusterMin      int
}

func DefaultMotifRules() MotifRules {
	const day = 24 * time.Hour

	return MotifRules{RecurringWindow: 45 * day, RecurringMin: 3, ClusterWindow: 14 * day, ClusterMin: 4}
}

type occurrence struct {
	ticket, unit NodeKey
	at           time.Time
}

// Motifs reports the densest window of each group of tickets that share a
// place and a category.
func (v View) Motifs(rules MotifRules) []Motif {
	type place struct {
		unit, lease, property NodeKey
		category              string
	}
	recurring, clusters := map[place][]occurrence{}, map[place][]occurrence{}
	for ticket := range v.Nodes(Ticket) {
		unit, ok := v.target(ticket.Key, On)
		if !ok {
			continue
		}
		seen := occurrence{ticket.Key, unit, ticket.At}

		for edge := range v.started(unit, For) {
			if edge.activeAt(ticket.At) {
				key := place{unit: unit, lease: edge.From, category: ticket.Ticket.Category}
				recurring[key] = append(recurring[key], seen)
			}
		}
		if property, ok := v.target(unit, PartOf); ok {
			key := place{property: property, category: ticket.Ticket.Category}
			clusters[key] = append(clusters[key], seen)
		}
	}

	motifs := []Motif{}
	for key, group := range recurring {
		if run := densest(group, rules.RecurringWindow, func(run []occurrence) int { return len(run) }, rules.RecurringMin); run != nil {
			motifs = append(motifs, newMotif(Recurring, key.category, []NodeKey{key.unit, key.lease}, run))
		}
	}
	for key, group := range clusters {
		if run := densest(group, rules.ClusterWindow, distinctUnits, rules.ClusterMin); run != nil {
			motifs = append(motifs, newMotif(Cluster, key.category, []NodeKey{key.property}, run))
		}
	}
	slices.SortFunc(motifs, func(a, b Motif) int {
		return cmp.Or(b.To.Compare(a.To), cmp.Compare(a.Kind, b.Kind), compareKeys(a.Shared[0], b.Shared[0]), cmp.Compare(a.Category, b.Category))
	})

	return motifs
}

func newMotif(kind MotifKind, category string, shared []NodeKey, run []occurrence) Motif {
	motif := Motif{Kind: kind, Category: category, Shared: shared, From: run[0].at, To: run[len(run)-1].at}
	for _, o := range run {
		motif.Tickets = append(motif.Tickets, o.ticket)
	}

	return motif
}

// densest returns the window with the highest size, the latest on a tie, or nil
// when none has at least least.
func densest(group []occurrence, window time.Duration, size func([]occurrence) int, least int) []occurrence {
	slices.SortFunc(group, func(a, b occurrence) int { return cmp.Or(a.at.Compare(b.at), compareKeys(a.ticket, b.ticket)) })

	var best []occurrence
	start := 0
	for end := range group {
		for group[end].at.Sub(group[start].at) > window {
			start++
		}
		if run := group[start : end+1]; size(run) >= max(least, size(best)) {
			best = run
		}
	}

	return best
}

func distinctUnits(run []occurrence) int {
	units := map[NodeKey]bool{}
	for _, o := range run {
		units[o.unit] = true
	}

	return len(units)
}
