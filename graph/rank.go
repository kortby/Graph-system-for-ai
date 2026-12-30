package graph

import (
	"cmp"
	"math"
	"slices"
	"time"
)

// PageRank follows edges backwards. Vendors have only outgoing edges, so rank
// must flow from the properties and tickets they work on to reach them at all.
func (v View) PageRank(damping float64, iterations int) map[NodeKey]float64 {
	var keys []NodeKey
	index := map[NodeKey]int{}
	for node := range v.Nodes() {
		index[node.Key] = len(keys)
		keys = append(keys, node.Key)
	}
	if len(keys) == 0 {
		return map[NodeKey]float64{}
	}

	links := make([][]int, len(keys))
	for i, key := range keys {
		for edge := range v.In(key) {
			links[i] = append(links[i], index[edge.From])
		}
	}

	n := float64(len(keys))
	rank := slices.Repeat([]float64{1 / n}, len(keys))
	for range iterations {
		stranded := 0.0
		next := make([]float64, len(keys))
		for i, targets := range links {
			if len(targets) == 0 {
				stranded += rank[i]
				continue
			}
			for _, target := range targets {
				next[target] += damping * rank[i] / float64(len(targets))
			}
		}
		for i := range next {
			next[i] += (1-damping)/n + damping*stranded/n
		}
		rank = next
	}

	ranks := make(map[NodeKey]float64, len(keys))
	for i, key := range keys {
		ranks[key] = rank[i]
	}

	return ranks
}

type VendorScore struct {
	Key         NodeKey `json:"key"`
	Ref         string  `json:"ref"`
	Name        string  `json:"name"`
	Score       float64 `json:"score"`
	Completion  float64 `json:"completion"`
	MedianHours float64 `json:"median_hours"`
	Centrality  float64 `json:"centrality"`
	Degree      int     `json:"degree"`
	Resolved    int     `json:"resolved"`
	Settled     int     `json:"settled"`
}

const (
	// pendingFor is how long an assignment may stay open before it counts
	// against its vendor.
	pendingFor = 14 * 24 * time.Hour

	// priorWeight is how much severity-weighted work a vendor needs before its
	// own record outweighs the portfolio's average.
	priorWeight = 15.0

	typicalHours = 48.0
)

// scoreVendors rates every visible vendor on its record up to the view's time.
func (v View) scoreVendors(ranks map[NodeKey]float64) map[NodeKey]VendorScore {
	type record struct {
		done, total       float64
		resolved, settled int
		hours             []float64
	}
	records := map[NodeKey]*record{}
	var done, total float64
	var hours []float64
	for ticket := range v.Nodes(Ticket) {
		facts := ticket.Ticket
		if facts.VendorID == nil {
			continue
		}
		if facts.ResolvedAt == nil && v.t.Sub(*facts.AssignedAt) < pendingFor {
			continue
		}

		key := NodeKey{Vendor, *facts.VendorID}
		if records[key] == nil {
			records[key] = &record{}
		}
		r, weight := records[key], float64(facts.Severity)
		r.settled++
		r.total += weight
		total += weight
		if facts.ResolvedAt != nil {
			took := facts.ResolvedAt.Sub(*facts.AssignedAt).Hours()
			r.resolved++
			r.done += weight
			done += weight
			r.hours = append(r.hours, took)
			hours = append(hours, took)
		}
	}

	average, usual := 0.5, typicalHours
	if total > 0 {
		average = done / total
	}
	if len(hours) > 0 {
		usual = median(hours)
	}
	highest := 0.0
	for vendor := range v.Nodes(Vendor) {
		highest = max(highest, ranks[vendor.Key])
	}

	scores := map[NodeKey]VendorScore{}
	for vendor := range v.Nodes(Vendor) {
		r := cmp.Or(records[vendor.Key], &record{})
		score := VendorScore{
			Key:         vendor.Key,
			Ref:         vendor.Ref,
			Name:        vendor.Label,
			Completion:  (r.done + priorWeight*average) / (r.total + priorWeight),
			MedianHours: usual,
			Centrality:  ranks[vendor.Key] / highest,
			Degree:      len(v.touching(vendor.Key)),
			Resolved:    r.resolved,
			Settled:     r.settled,
		}
		if len(r.hours) > 0 {
			score.MedianHours = median(r.hours)
		}
		speed := typicalHours / (typicalHours + score.MedianHours)
		score.Score = 100 * (0.55*score.Completion + 0.30*speed + 0.15*score.Centrality)
		scores[vendor.Key] = score
	}

	return scores
}

func median(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}

	return (sorted[middle-1] + sorted[middle]) / 2
}

func byScore(a, b VendorScore) int {
	if math.Abs(a.Score-b.Score) > 1e-9 {
		return cmp.Compare(b.Score, a.Score)
	}

	return compareKeys(a.Key, b.Key)
}
