package simulations

import (
	"cmp"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/graph"
	"app/models"
	"app/portfolio"
	"app/replay"
	"app/services"
)

type Reseed struct {
	Seed int64 `json:"seed"`
}

func (f *Reseed) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Seed, rule.Required, rule.Min(1), rule.Max(1_000_000)))
}

func Show(r *web.Request) *web.Response {
	moment, err := replay.Open(r)
	if err != nil {
		return web.Fail(err)
	}
	analysis, err := moment.View.Analyze(r)
	if err != nil {
		return web.Fail(err)
	}

	shared := map[string]graph.Node{}
	for _, motif := range analysis.Motifs {
		for _, key := range motif.Shared {
			shared[key.String()], _ = analysis.Node(key)
		}
	}

	return inertia.Render("Simulation/Show", moment.Props(inertia.Props{
		"stats":       analysis.Stats(),
		"vendors":     analysis.Vendors(),
		"motifs":      analysis.Motifs,
		"motifNodes":  shared,
		"canReseed":   canReseed(r, moment.Organization),
		"firstReplay": moment.Organization.ClockAt.UTC().AddDate(-1, 0, 0).Format("2006-01-02"),
	}))
}

// Store replaces the portfolio with a new one of the same size.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Reseed]()
	if err != nil {
		return web.Fail(err)
	}
	org, err := models.CurrentOrganization(r)
	if err != nil {
		return web.Fail(err)
	}
	if !canReseed(r, org) {
		return web.Fail(auth.Deny("Only a synthetic portfolio outside production can be re-seeded."))
	}
	snapshot, err := services.From(r).Graph.Snapshot(r, org.ID)
	if err != nil {
		return web.Fail(err)
	}

	cfg := portfolio.DefaultConfig()
	cfg.Seed = uint64(form.Seed)
	size := snapshot.At(org.ClockAt).Stats().Nodes
	cfg.Properties = cmp.Or(size[graph.Property], cfg.Properties)
	cfg.Units = cmp.Or(size[graph.Unit], cfg.Units)
	cfg.Tickets = cmp.Or(size[graph.Ticket], cfg.Tickets)
	cfg.Vendors = cmp.Or(size[graph.Vendor], cfg.Vendors)

	p, err := portfolio.Generate(cfg)
	if err != nil {
		return web.Fail(err)
	}
	if err := portfolio.Replace(r, org.ID, p); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("simulation.show")
}

func canReseed(r *web.Request, org models.Organization) bool {
	return org.IsSynthetic && config.From(r).App.Env != "production"
}
