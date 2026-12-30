package tickets

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/graph"
	"app/portfolio"
	"app/replay"
)

const perPage = 25

type Filters struct {
	Search   string `json:"search"`
	Status   string `json:"status"`
	Level    string `json:"level"`
	Category string `json:"category"`
	Page     int    `json:"page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("open", "resolved", "all")),
		rule.Field(&f.Level, rule.In("low", "medium", "high", "critical")),
		rule.Field(&f.Category, rule.In(portfolio.Categories...)),
		rule.Field(&f.Page, rule.Min(1)),
	)
}

type row struct {
	ID         int64              `json:"id"`
	Ref        string             `json:"ref"`
	Title      string             `json:"title"`
	Category   string             `json:"category"`
	OpenedAt   time.Time          `json:"opened_at"`
	ResolvedAt *time.Time         `json:"resolved_at"`
	Unit       string             `json:"unit"`
	Property   string             `json:"property"`
	Risk       graph.RiskScore    `json:"risk"`
	Motifs     []graph.MotifKind  `json:"motifs"`
	Vendor     *graph.VendorScore `json:"vendor"`
}

func Index(r *web.Request) *web.Response {
	moment, err := replay.Open(r)
	if err != nil {
		return web.Fail(err)
	}
	filters := Filters{Status: "open", Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	analysis, err := moment.View.Analyze(r)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := queue(analysis, filters)
	if err != nil {
		return web.Fail(err)
	}

	pages := max(1, (len(rows)+perPage-1)/perPage)
	filters.Page = min(filters.Page, pages)
	shown := rows[(filters.Page-1)*perPage : min(filters.Page*perPage, len(rows))]
	for i := range shown {
		if err := recommend(analysis, &shown[i]); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Tickets/Index", moment.Props(inertia.Props{
		"tickets":    shown,
		"total":      len(rows),
		"pages":      pages,
		"filters":    filters,
		"categories": portfolio.Categories,
	}))
}

// queue scores the tickets that match filters, riskiest first.
func queue(a *graph.Analysis, filters Filters) ([]row, error) {
	rows := []row{}
	for node := range a.Nodes(graph.Ticket) {
		if !matches(node, filters) {
			continue
		}

		features, err := a.Features(node.Key)
		if err != nil {
			return nil, err
		}
		risk := features.Risk()
		if filters.Level != "" && risk.Level != filters.Level {
			continue
		}

		item := row{
			ID: node.Key.ID, Ref: node.Ref, Title: node.Label, Category: node.Ticket.Category,
			OpenedAt: node.At, ResolvedAt: node.Ticket.ResolvedAt, Risk: risk, Motifs: []graph.MotifKind{},
		}
		for _, motif := range a.MotifsOf(node.Key) {
			item.Motifs = append(item.Motifs, motif.Kind)
		}
		rows = append(rows, item)
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		return cmp.Or(cmp.Compare(b.Risk.Value, a.Risk.Value), b.OpenedAt.Compare(a.OpenedAt))
	})

	return rows, nil
}

func matches(node graph.Node, filters Filters) bool {
	switch {
	case filters.Status == "open" && node.Ticket.ResolvedAt != nil,
		filters.Status == "resolved" && node.Ticket.ResolvedAt == nil,
		filters.Category != "" && node.Ticket.Category != filters.Category:
		return false
	}

	return strings.Contains(strings.ToLower(node.Ref+" "+node.Label), strings.ToLower(filters.Search))
}

func recommend(a *graph.Analysis, item *row) error {
	ticket := graph.NodeKey{Kind: graph.Ticket, ID: item.ID}
	for on := range a.Out(ticket, graph.On) {
		unit, _ := a.Node(on.To)
		item.Unit = unit.Ref
		for part := range a.Out(on.To, graph.PartOf) {
			property, _ := a.Node(part.To)
			item.Property = property.Label
		}
	}

	vendors, err := a.RankVendors(ticket)
	if err != nil {
		return err
	}
	if len(vendors) > 0 {
		item.Vendor = &vendors[0]
	}

	return nil
}
