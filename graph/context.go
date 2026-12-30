package graph

import (
	"fmt"
	"slices"
	"strings"
)

const maxCandidates = 3

// TriageContext is everything a model may use to write about a ticket. A note
// is grounded only when it cites nothing beyond Refs and Candidates.
type TriageContext struct {
	Ticket     Node
	Text       string
	Refs       []string
	Candidates []VendorScore
	Features   Features
	Risk       RiskScore
	Motifs     []Motif
}

// TriageContext describes the two hops around a ticket. It names tenants only
// by ref, because a note doesn't need to know who they are.
func (a *Analysis) TriageContext(ticket NodeKey, maxNodes int) (TriageContext, error) {
	features, err := a.Features(ticket)
	if err != nil {
		return TriageContext{}, err
	}
	candidates, err := a.RankVendors(ticket)
	if err != nil {
		return TriageContext{}, err
	}
	sub, err := a.Neighborhood(ticket, Limits{Hops: 2, Nodes: maxNodes, Fanout: 12})
	if err != nil {
		return TriageContext{}, err
	}

	node, _ := a.Node(ticket)
	c := TriageContext{
		Ticket:     node,
		Candidates: candidates[:min(maxCandidates, len(candidates))],
		Features:   features,
		Risk:       features.Risk(),
		Motifs:     a.MotifsOf(ticket),
	}

	var text strings.Builder
	fmt.Fprintf(&text, "As of %s. Ticket to triage: %s\n\nNodes:\n", a.t.Format("2006-01-02"), node.Ref)
	refs := map[NodeKey]string{}
	for _, n := range sub.Nodes {
		refs[n.Key] = n.Ref
		c.Refs = append(c.Refs, n.Ref)
		fmt.Fprintf(&text, "- %s\n", describe(n))
	}

	text.WriteString("\nRelationships:\n")
	for _, edge := range sub.Edges {
		fmt.Fprintf(&text, "- %s %s %s since %s\n", refs[edge.From], edge.Kind, refs[edge.To], edge.At.Format("2006-01-02"))
	}

	fmt.Fprintf(&text, "\nComputed facts:\n- risk: %.0f of 100 (%s)\n- days from opening to resolution, or to today if still open: %.0f\n- tickets on this unit in the last 90 days: %d\n",
		c.Risk.Value, c.Risk.Level, features.AgeDays, features.UnitVelocity90d)
	if features.Occupied {
		fmt.Fprintf(&text, "- days the current lease has run: %d\n", features.LeaseTenureDays)
	} else {
		text.WriteString("- the unit is vacant\n")
	}
	for _, motif := range c.Motifs {
		fmt.Fprintf(&text, "- %s %s pattern: %d tickets from %s to %s\n",
			motif.Kind, motif.Category, len(motif.Tickets), motif.From.Format("2006-01-02"), motif.To.Format("2006-01-02"))
	}

	text.WriteString("\nVendors you may recommend, best first:\n")
	for _, vendor := range c.Candidates {
		if !slices.Contains(c.Refs, vendor.Ref) {
			c.Refs = append(c.Refs, vendor.Ref)
		}
		fmt.Fprintf(&text, "- %s %s: score %.0f, completes %.0f%%, median %.0f hours\n",
			vendor.Ref, vendor.Name, vendor.Score, 100*vendor.Completion, vendor.MedianHours)
	}
	if len(c.Candidates) == 0 {
		text.WriteString("- none\n")
	}
	c.Text = text.String()

	return c, nil
}

func describe(n Node) string {
	switch n.Key.Kind {
	case Tenant, Lease:
		return fmt.Sprintf("%s %s", n.Ref, n.Key.Kind)
	case Ticket:
		status := "open"
		if n.Ticket.ResolvedAt != nil {
			status = "resolved " + n.Ticket.ResolvedAt.Format("2006-01-02")
		}

		return fmt.Sprintf("%s ticket, %s, severity %d, opened %s, %s: %q", n.Ref, n.Ticket.Category, n.Ticket.Severity, n.At.Format("2006-01-02"), status, n.Ticket.Description)
	case Vendor:
		return fmt.Sprintf("%s vendor %q, %s", n.Ref, n.Label, n.Trade)
	default:
		return fmt.Sprintf("%s %s %q", n.Ref, n.Key.Kind, n.Label)
	}
}
