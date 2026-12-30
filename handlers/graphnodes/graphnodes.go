package graphnodes

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/graph"
	"app/models"
	"app/replay"
)

type options struct {
	Hops int `json:"hops"`
}

func (o *options) Rules() validation.Rules {
	return validation.For(o, rule.Field(&o.Hops, rule.Min(1), rule.Max(4)))
}

type triage struct {
	Features graph.Features      `json:"features"`
	Risk     graph.RiskScore     `json:"risk"`
	Vendors  []graph.VendorScore `json:"vendors"`
	Motifs   []graph.Motif       `json:"motifs"`
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	moment, err := replay.Open(r)
	if err != nil {
		return web.Fail(err)
	}
	chosen := options{Hops: 3}
	if err := r.QueryInto(&chosen); err != nil {
		return web.Fail(err)
	}

	key := graph.NodeKey{Kind: graph.NodeKind(r.PathValue("kind")), ID: id}
	node, ok := moment.View.Node(key)
	if !ok {
		return replay.Fail(graph.ErrNodeNotFound)
	}
	impact, err := moment.View.BlastRadius(key, graph.Limits{Hops: chosen.Hops, Nodes: 80, Fanout: 25})
	if err != nil {
		return replay.Fail(err)
	}
	sub, err := moment.View.Neighborhood(key, graph.Limits{Hops: 2, Nodes: 60, Fanout: 20})
	if err != nil {
		return replay.Fail(err)
	}

	props := inertia.Props{
		"node":   node,
		"graph":  merge(moment.View, sub, impact),
		"impact": impact,
		"hops":   chosen.Hops,
		"triage": nil,
		"note":   nil,
	}
	if key.Kind == graph.Ticket {
		details, err := describe(r, moment.View, key)
		if err != nil {
			return replay.Fail(err)
		}
		props["triage"] = details
		props["note"] = inertia.Lazy(func(ctx context.Context) (*models.TriageNote, error) {
			return latestNote(ctx, moment, id)
		})
	}

	return inertia.Render("Graph/Show", moment.Props(props))
}

// merge adds the nodes and edges that the impact's paths use, so the page can
// draw every proof.
func merge(v graph.View, sub graph.Subgraph, impact graph.Impact) graph.Subgraph {
	type identity struct {
		kind     graph.EdgeKind
		from, to graph.NodeKey
		at       int64
	}
	nodes, edges := map[graph.NodeKey]bool{}, map[identity]bool{}
	for _, node := range sub.Nodes {
		nodes[node.Key] = true
	}
	for _, edge := range sub.Edges {
		edges[identity{edge.Kind, edge.From, edge.To, edge.At.UnixNano()}] = true
	}

	for _, reached := range impact.Reached {
		if !nodes[reached.Key] {
			node, _ := v.Node(reached.Key)
			nodes[reached.Key] = true
			sub.Nodes = append(sub.Nodes, node)
		}
		for _, edge := range reached.Path.Edges {
			id := identity{edge.Kind, edge.From, edge.To, edge.At.UnixNano()}
			if !edges[id] {
				edges[id] = true
				sub.Edges = append(sub.Edges, edge)
			}
		}
	}
	sub.Truncated = sub.Truncated || impact.Truncated

	return sub
}

func describe(ctx context.Context, v graph.View, ticket graph.NodeKey) (triage, error) {
	analysis, err := v.Analyze(ctx)
	if err != nil {
		return triage{}, err
	}
	features, err := analysis.Features(ticket)
	if err != nil {
		return triage{}, err
	}
	vendors, err := analysis.RankVendors(ticket)
	if err != nil {
		return triage{}, err
	}

	return triage{Features: features, Risk: features.Risk(), Vendors: vendors, Motifs: analysis.MotifsOf(ticket)}, nil
}

func latestNote(ctx context.Context, moment replay.Moment, ticketID int64) (*models.TriageNote, error) {
	notes, err := model.Query[models.TriageNote]().
		WhereEq("org_id", moment.Organization.ID).
		WhereEq("ticket_id", ticketID).
		WhereEq("as_of", moment.AsOf).
		OrderByDesc("id").
		Limit(1).
		Get(ctx)
	if err != nil || len(notes) == 0 {
		return nil, err
	}

	return &notes[0], nil
}
