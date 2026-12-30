package graph

import (
	"context"
	"math"
	"slices"
	"time"

	"go.laravel.com/task"
)

const (
	pageRankDamping    = 0.85
	pageRankIterations = 40
	velocityWindow     = 90 * 24 * time.Hour
)

// Analysis holds the portfolio-wide results that scoring one ticket needs, so a
// page of tickets computes them once.
type Analysis struct {
	View
	Motifs []Motif

	vendors map[NodeKey]VendorScore
	motifs  map[NodeKey][]Motif
}

func (v View) Analyze(ctx context.Context) (*Analysis, error) {
	vendors, motifs, err := task.Both(ctx,
		func(context.Context) (map[NodeKey]VendorScore, error) {
			return v.scoreVendors(v.PageRank(pageRankDamping, pageRankIterations)), nil
		},
		func(context.Context) ([]Motif, error) {
			return v.Motifs(DefaultMotifRules()), nil
		},
	)
	if err != nil {
		return nil, err
	}

	a := &Analysis{View: v, Motifs: motifs, vendors: vendors, motifs: map[NodeKey][]Motif{}}
	for _, motif := range motifs {
		for _, ticket := range motif.Tickets {
			a.motifs[ticket] = append(a.motifs[ticket], motif)
		}
	}

	return a, nil
}

// Vendors returns every vendor, best first.
func (a *Analysis) Vendors() []VendorScore {
	scores := make([]VendorScore, 0, len(a.vendors))
	for _, score := range a.vendors {
		scores = append(scores, score)
	}
	slices.SortFunc(scores, byScore)

	return scores
}

// RankVendors returns the vendors who may take a ticket, best first: those of
// its trade with an active contract for its property.
func (a *Analysis) RankVendors(ticket NodeKey) ([]VendorScore, error) {
	node, ok := a.Node(ticket)
	if !ok || node.Ticket == nil {
		return nil, ErrNodeNotFound
	}

	scores := []VendorScore{}
	unit, _ := a.target(ticket, On)
	property, _ := a.target(unit, PartOf)
	for edge := range a.In(property, Serves) {
		vendor, _ := a.Node(edge.From)
		if vendor.Trade == node.Ticket.Category {
			scores = append(scores, a.vendors[edge.From])
		}
	}
	slices.SortFunc(scores, byScore)

	return scores, nil
}

func (a *Analysis) MotifsOf(ticket NodeKey) []Motif {
	if motifs := a.motifs[ticket]; motifs != nil {
		return motifs
	}

	return []Motif{}
}

// Features describes a ticket by its position in the graph.
type Features struct {
	Severity          int     `json:"severity"`
	Degree            int     `json:"degree"`
	UnitVelocity90d   int     `json:"unit_velocity_90d"`
	VendorMedianHours float64 `json:"vendor_median_hours"`
	Occupied          bool    `json:"occupied"`
	LeaseTenureDays   int     `json:"lease_tenure_days"`
	Affected          int     `json:"affected"`
	Motifs            int     `json:"motifs"`
	AgeDays           float64 `json:"age_days"`
}

func (a *Analysis) Features(ticket NodeKey) (Features, error) {
	node, ok := a.Node(ticket)
	if !ok || node.Ticket == nil {
		return Features{}, ErrNodeNotFound
	}

	impact, err := a.BlastRadius(ticket, Limits{Hops: 3, Nodes: 200, Fanout: 50})
	if err != nil {
		return Features{}, err
	}

	features := Features{
		Severity: node.Ticket.Severity,
		Degree:   len(a.touching(ticket)),
		Affected: impact.Counts[Tenant] + impact.Counts[Lease],
		Motifs:   len(a.motifs[ticket]),
		AgeDays:  a.t.Sub(node.At).Hours() / 24,
	}
	if node.Ticket.ResolvedAt != nil {
		features.AgeDays = node.Ticket.ResolvedAt.Sub(node.At).Hours() / 24
	}
	if node.Ticket.VendorID != nil {
		features.VendorMedianHours = a.vendors[NodeKey{Vendor, *node.Ticket.VendorID}].MedianHours
	}

	unit, _ := a.target(ticket, On)
	for edge := range a.In(unit, On) {
		if a.t.Sub(edge.At) <= velocityWindow {
			features.UnitVelocity90d++
		}
	}
	for edge := range a.In(unit, For) {
		features.Occupied = true
		features.LeaseTenureDays = int(a.t.Sub(edge.At).Hours() / 24)
	}

	return features, nil
}

type RiskScore struct {
	Value   float64            `json:"value"`
	Level   string             `json:"level"`
	Factors map[string]float64 `json:"factors"`
}

// Risk combines features into a score from 0 to 100. The weights are starting
// points chosen by hand, not fitted to outcomes.
func (f Features) Risk() RiskScore {
	factors := map[string]float64{
		"severity":     40 * float64(f.Severity) / 5,
		"velocity":     25 * min(1, float64(f.UnitVelocity90d-1)/4),
		"motif":        20 * min(1, float64(f.Motifs)),
		"blast_radius": 10 * min(1, float64(f.Affected)/3),
		"age":          5 * min(1, f.AgeDays/14),
	}

	score := RiskScore{Factors: factors}
	for _, name := range []string{"severity", "velocity", "motif", "blast_radius", "age"} {
		score.Value += factors[name]
	}
	score.Value = math.Round(score.Value)
	switch {
	case score.Value >= 75:
		score.Level = "critical"
	case score.Value >= 55:
		score.Level = "high"
	case score.Value >= 35:
		score.Level = "medium"
	default:
		score.Level = "low"
	}

	return score
}
