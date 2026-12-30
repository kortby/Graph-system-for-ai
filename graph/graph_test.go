package graph

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func days(n int) time.Time { return start.AddDate(0, 0, n) }

func key(kind NodeKind, id int64) NodeKey { return NodeKey{kind, id} }

// building has property 1 with units 1 to 5. Lease 1 runs on unit 1 for days 0
// to 100 and lease 2 follows it. Vendors 1 and 2 are plumbers under contract.
func building(tickets ...Node) ([]Node, []Edge) {
	nodes := []Node{
		{Key: key(Property, 1), Ref: "P-1", At: start},
		{Key: key(Lease, 1), Ref: "L-1", At: start}, {Key: key(Lease, 2), Ref: "L-2", At: days(100)},
		{Key: key(Tenant, 1), Ref: "T-1", Label: "Ada Secret", At: start},
		{Key: key(Vendor, 1), Ref: "V-1", Trade: "plumbing", At: start}, {Key: key(Vendor, 2), Ref: "V-2", Trade: "plumbing", At: start},
		{Key: key(Vendor, 3), Ref: "V-3", Trade: "hvac", At: start},
	}
	edges := []Edge{
		{Kind: For, From: key(Lease, 1), To: key(Unit, 1), At: start, Ended: new(days(100))},
		{Kind: For, From: key(Lease, 2), To: key(Unit, 1), At: days(100)},
		{Kind: Signs, From: key(Tenant, 1), To: key(Lease, 1), At: start},
	}
	for id := range int64(5) {
		nodes = append(nodes, Node{Key: key(Unit, id+1), Ref: "U-" + string(rune('1'+id)), At: start})
		edges = append(edges, Edge{Kind: PartOf, From: key(Unit, id+1), To: key(Property, 1), At: start})
	}
	for id := range int64(3) {
		edges = append(edges, Edge{Kind: Serves, From: key(Vendor, id+1), To: key(Property, 1), At: start})
	}
	for _, ticket := range tickets {
		nodes = append(nodes, ticket)
		if ticket.Ticket.ResolvedAt != nil {
			edges = append(edges, Edge{Kind: Resolved, From: key(Vendor, *ticket.Ticket.VendorID), To: ticket.Key, At: *ticket.Ticket.ResolvedAt})
		}
	}

	return nodes, edges
}

func ticket(id int64, day int) Node {
	return Node{Key: key(Ticket, id), Ref: "K-" + string(rune('0'+id)), At: days(day), Ticket: &TicketFacts{Category: "plumbing", Severity: 3}}
}

func handled(node Node, vendor int64, resolvedAfter int) Node {
	node.Ticket.VendorID, node.Ticket.AssignedAt = &vendor, new(node.At)
	if resolvedAfter > 0 {
		node.Ticket.ResolvedAt = new(node.At.AddDate(0, 0, resolvedAfter))
	}

	return node
}

func snapshot(t *testing.T, units map[int64]int64, tickets ...Node) *Snapshot {
	t.Helper()
	nodes, edges := building(tickets...)
	for _, node := range tickets {
		unit := units[node.Key.ID]
		if unit == 0 {
			unit = 1
		}
		edges = append(edges, Edge{Kind: On, From: node.Key, To: key(Unit, unit), At: node.At})
	}
	s, err := New(1, 1, nodes, edges)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func TestNewRefusesBrokenGraphs(t *testing.T) {
	nodes, edges := building()
	for name, extra := range map[string]Edge{
		"dangling":  {Kind: PartOf, From: key(Unit, 99), To: key(Property, 1), At: start},
		"duplicate": edges[0],
	} {
		if _, err := New(1, 1, nodes, append(slices.Clone(edges), extra)); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got error %v", name, err)
		}
	}
	if _, err := New(1, 1, append(nodes, nodes[0]), edges); err == nil {
		t.Error("accepted a duplicate node")
	}

	again := edges[0]
	again.At = days(200)
	if _, err := New(1, 1, nodes, append(edges, again)); err != nil {
		t.Errorf("refused the same pair at a new time: %v", err)
	}
}

func TestAViewHidesTheFuture(t *testing.T) {
	s := snapshot(t, nil, handled(ticket(1, 10), 1, 5))

	if _, ok := s.At(days(9)).Node(key(Ticket, 1)); ok {
		t.Error("the ticket shows before it opens")
	}

	before := s.At(days(12))
	node, _ := before.Node(key(Ticket, 1))
	if node.Ticket.ResolvedAt != nil || len(slices.Collect(before.In(key(Ticket, 1), Resolved))) != 0 {
		t.Error("the resolution shows before it happens")
	}
	for edge := range before.In(key(Unit, 1), For) {
		if edge.Ended != nil {
			t.Error("a lease reveals its future end")
		}
	}

	after, _ := s.At(days(15)).Node(key(Ticket, 1))
	if after.Ticket.ResolvedAt == nil {
		t.Error("the resolution never shows")
	}
	if leases := slices.Collect(s.At(days(100)).In(key(Unit, 1), For)); len(leases) != 1 || leases[0].From != key(Lease, 2) {
		t.Errorf("got leases %v on the handover day, want only the new one", leases)
	}
}

func TestAnalysisIgnoresEverythingAfterItsTime(t *testing.T) {
	past := []Node{handled(ticket(1, 1), 1, 2), handled(ticket(2, 5), 2, 4)}
	future := []Node{handled(ticket(3, 40), 2, 1), ticket(4, 41), ticket(5, 42)}

	alone := analyze(t, snapshot(t, nil, past...).At(days(30)))
	within := analyze(t, snapshot(t, nil, append(past, future...)...).At(days(30)))

	a, b := alone.Vendors(), within.Vendors()
	if !slices.Equal(a, b) {
		t.Errorf("future tickets changed vendor scores:\n%v\n%v", a, b)
	}
	if len(within.Motifs) != 0 {
		t.Errorf("future tickets made a motif: %v", within.Motifs)
	}
}

func TestBlastRadiusProvesEachNodeWithAShortestPath(t *testing.T) {
	v := snapshot(t, nil, ticket(1, 10)).At(days(20))
	impact, err := v.BlastRadius(key(Ticket, 1), Limits{Hops: 3, Nodes: 100, Fanout: 50})
	if err != nil {
		t.Fatal(err)
	}

	distances := map[NodeKey]int{}
	for _, r := range impact.Reached {
		distances[r.Key] = r.Distance
		if len(r.Path.Edges) != r.Distance || len(r.Path.Nodes) != r.Distance+1 || r.Path.Nodes[r.Distance] != r.Key {
			t.Errorf("%s has a broken path: %+v", r.Key, r.Path)
		}
	}
	for want, distance := range map[NodeKey]int{key(Unit, 1): 1, key(Lease, 1): 2, key(Property, 1): 2, key(Tenant, 1): 3, key(Unit, 5): 3} {
		if distances[want] != distance {
			t.Errorf("%s is %d hops away, want %d", want, distances[want], distance)
		}
	}
	if impact.Counts[Vendor] != 0 || impact.Truncated {
		t.Errorf("unexpected impact: %+v", impact.Counts)
	}

	reachable, err := v.Reachable(key(Ticket, 1), Limits{Hops: 3})
	if err != nil || len(reachable) != len(impact.Reached) {
		t.Errorf("depth-first reached %d nodes (%v), breadth-first %d", len(reachable), err, len(impact.Reached))
	}
}

func TestTraversalReportsItsLimits(t *testing.T) {
	v := snapshot(t, nil).At(days(20))
	for name, limits := range map[string]Limits{"fan-out": {Hops: 1, Nodes: 100, Fanout: 2}, "nodes": {Hops: 1, Nodes: 3, Fanout: 100}} {
		impact, err := v.BlastRadius(key(Property, 1), limits)
		if err != nil {
			t.Fatal(err)
		}
		if !impact.Truncated || len(impact.Reached) != 2 {
			t.Errorf("%s: reached %d, truncated %t", name, len(impact.Reached), impact.Truncated)
		}
	}
	if _, err := v.BlastRadius(key(Unit, 99), Limits{Hops: 1}); !errors.Is(err, ErrNodeNotFound) {
		t.Errorf("got %v for a missing node", err)
	}
}

func TestPageRankReachesVendorsAndSumsToOne(t *testing.T) {
	v := snapshot(t, nil, handled(ticket(1, 1), 1, 1), handled(ticket(2, 2), 1, 1)).At(days(20))
	ranks := v.PageRank(0.85, 40)

	total := 0.0
	for _, rank := range ranks {
		total += rank
	}
	if math.Abs(total-1) > 1e-9 {
		t.Errorf("ranks sum to %v", total)
	}
	if ranks[key(Vendor, 1)] <= ranks[key(Vendor, 2)] {
		t.Error("the busier vendor doesn't rank higher")
	}
}

func TestVendorsRankByTheirRecord(t *testing.T) {
	a := analyze(t, snapshot(t, nil,
		handled(ticket(1, 1), 1, 1), handled(ticket(2, 10), 1, 1), handled(ticket(3, 30), 1, 1),
		handled(ticket(4, 1), 2, 20), handled(ticket(5, 40), 2, 0), handled(ticket(6, 50), 2, 0),
		ticket(7, 90),
	).At(days(95)))

	vendors, err := a.RankVendors(key(Ticket, 7))
	if err != nil {
		t.Fatal(err)
	}
	if len(vendors) != 2 || vendors[0].Ref != "V-1" {
		t.Fatalf("got %+v, want the reliable plumber first and no hvac vendor", vendors)
	}
	if vendors[1].Settled != 3 || vendors[1].Resolved != 1 {
		t.Errorf("got %+v, want 1 of 3 resolved", vendors[1])
	}
}

func TestAFreshAssignmentDoesNotCountAgainstAVendor(t *testing.T) {
	a := analyze(t, snapshot(t, nil, handled(ticket(1, 10), 1, 0)).At(days(12)))
	for _, vendor := range a.Vendors() {
		if vendor.Settled != 0 {
			t.Errorf("%s already has a settled ticket", vendor.Ref)
		}
	}
}

func TestRecurringTicketsNeedOneLeaseAndOneWindow(t *testing.T) {
	recurring := func(tickets ...Node) int {
		count := 0
		for _, motif := range snapshot(t, nil, tickets...).At(days(300)).Motifs(DefaultMotifRules()) {
			if motif.Kind == Recurring {
				count++
			}
		}

		return count
	}

	if got := recurring(ticket(1, 10), ticket(2, 30), ticket(3, 55)); got != 1 {
		t.Errorf("a 45-day run made %d motifs", got)
	}
	if got := recurring(ticket(1, 10), ticket(2, 30), ticket(3, 56)); got != 0 {
		t.Errorf("a 46-day run made %d motifs", got)
	}
	if got := recurring(ticket(1, 90), ticket(2, 95), ticket(3, 105)); got != 0 {
		t.Errorf("tickets under two leases made %d motifs", got)
	}
}

func TestClustersCountDistinctUnits(t *testing.T) {
	tickets := []Node{ticket(1, 1), ticket(2, 2), ticket(3, 3), ticket(4, 4)}
	clusters := func(units map[int64]int64) int {
		count := 0
		for _, motif := range snapshot(t, units, tickets...).At(days(20)).Motifs(DefaultMotifRules()) {
			if motif.Kind == Cluster {
				count++
			}
		}

		return count
	}

	if got := clusters(map[int64]int64{1: 1, 2: 2, 3: 3, 4: 4}); got != 1 {
		t.Errorf("four units made %d clusters", got)
	}
	if got := clusters(map[int64]int64{1: 1, 2: 1, 3: 2, 4: 3}); got != 0 {
		t.Errorf("three units made %d clusters", got)
	}
}

func TestTriageContextIsBoundedAndOmitsTenantNames(t *testing.T) {
	a := analyze(t, snapshot(t, nil, ticket(1, 10), ticket(2, 12)).At(days(20)))
	c, err := a.TriageContext(key(Ticket, 1), 60)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"K-1", "U-1", "P-1", "L-1", "V-1"} {
		if !slices.Contains(c.Refs, want) {
			t.Errorf("%s is missing from %v", want, c.Refs)
		}
	}
	if strings.Contains(c.Text, "Secret") || slices.Contains(c.Refs, "U-5") {
		t.Errorf("the context says too much:\n%s", c.Text)
	}

	small, err := a.TriageContext(key(Ticket, 1), 2)
	if err != nil || strings.Count(small.Text, "ticket, plumbing") != 1 {
		t.Errorf("the node limit was ignored (%v):\n%s", err, small.Text)
	}
}

func TestTheContextStatesFactsAModelWouldGetWrong(t *testing.T) {
	west := time.FixedZone("west", -8*60*60)
	s := snapshot(t, map[int64]int64{2: 4}, ticket(1, 10), ticket(2, 10))
	a := analyze(t, s.At(days(20).In(west)))

	for id, want := range map[int64]string{1: "days the current lease has run: 20", 2: "the unit is vacant"} {
		c, err := a.TriageContext(key(Ticket, id), 60)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{want, "As of 2026-01-21", "if still open: 10"} {
			if !strings.Contains(c.Text, want) {
				t.Errorf("ticket %d: %q is missing from\n%s", id, want, c.Text)
			}
		}
	}
}

func TestAnEmptyGraphHasEmptyAnswers(t *testing.T) {
	s, err := New(1, 0, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	a := analyze(t, s.At(start))
	if len(a.Vendors()) != 0 || len(a.Motifs) != 0 || len(a.PageRank(0.85, 5)) != 0 {
		t.Error("an empty graph gave results")
	}
}

func TestATicketNobodyCanTakeHasNoCandidates(t *testing.T) {
	lonely := ticket(1, 10)
	lonely.Ticket.Category = "pest"
	a := analyze(t, snapshot(t, map[int64]int64{1: 4}, lonely).At(days(20)))
	c, err := a.TriageContext(key(Ticket, 1), 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Candidates) != 0 || c.Features.LeaseTenureDays != 0 || c.Features.Affected != 0 {
		t.Errorf("got %+v", c.Features)
	}
}

func analyze(t *testing.T, v View) *Analysis {
	t.Helper()
	a, err := v.Analyze(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	return a
}
