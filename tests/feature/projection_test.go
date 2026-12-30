package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/graph"
	"app/models"
	"app/portfolio"
	"app/tests"

	"go.laravel.com/laraveltest"
)

func smallPortfolio(t *testing.T) portfolio.Portfolio {
	t.Helper()
	cfg := portfolio.DefaultConfig()
	cfg.Properties, cfg.Units, cfg.Tickets, cfg.Vendors = 4, 30, 60, 12
	p, err := portfolio.Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func seededOrganization(t testing.TB, client *laraveltest.Client, p portfolio.Portfolio) models.Organization {
	t.Helper()
	org := client.Create(factories.Organization)
	if err := portfolio.Replace(client.Context(), org.ID, p); err != nil {
		t.Fatal(err)
	}
	client.Refresh(&org)

	return org
}

func countEdges(t *testing.T, client *laraveltest.Client, orgID int64) int {
	t.Helper()
	count, err := db.Table("graph_edges").WhereEq("org_id", orgID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return count
}

func TestReplacingAPortfolioProjectsEveryRelationship(t *testing.T) {
	client := tests.New(t)
	p := smallPortfolio(t)
	org := seededOrganization(t, client, p)

	want := len(p.Units) + len(p.Leases) + len(p.Tickets) + len(p.Contracts)
	for _, lease := range p.Leases {
		want += len(lease.Tenants)
	}
	for _, ticket := range p.Tickets {
		if ticket.ResolvedAt != nil {
			want++
		}
	}
	if got := countEdges(t, client, org.ID); got != want {
		t.Errorf("got %d edges, want %d", got, want)
	}
	if !org.ClockAt.Equal(p.Config.Anchor) {
		t.Errorf("clock is %v, want the anchor", org.ClockAt)
	}
}

func TestProjectingAndReplacingAgainAddNoDuplicates(t *testing.T) {
	client := tests.New(t)
	p := smallPortfolio(t)
	org := seededOrganization(t, client, p)
	before := countEdges(t, client, org.ID)

	if err := graph.Project(client.Context(), org.ID); err != nil {
		t.Fatal(err)
	}
	if err := portfolio.Replace(client.Context(), org.ID, p); err != nil {
		t.Fatal(err)
	}

	if got := countEdges(t, client, org.ID); got != before {
		t.Errorf("got %d edges after repeating, want %d", got, before)
	}
}

func TestReplacingOneOrganizationLeavesOthersAlone(t *testing.T) {
	client := tests.New(t)
	p := smallPortfolio(t)
	first, second := seededOrganization(t, client, p), seededOrganization(t, client, p)
	before := countEdges(t, client, second.ID)

	if err := portfolio.Replace(client.Context(), first.ID, p); err != nil {
		t.Fatal(err)
	}

	if got := countEdges(t, client, second.ID); got != before {
		t.Errorf("the other organization has %d edges, want %d", got, before)
	}
}

func TestTheDatabaseRefusesInvalidEdges(t *testing.T) {
	client := tests.New(t)
	p := smallPortfolio(t)
	mine, theirs := seededOrganization(t, client, p), seededOrganization(t, client, p)
	node := func(orgID int64, kind string) int64 {
		id, err := db.Table("graph_nodes").WhereEq("org_id", orgID).WhereEq("node_type", kind).OrderBy("node_id").Value[int64](client.Context(), "node_id")
		if err != nil {
			t.Fatal(err)
		}

		return id
	}
	unit, property := node(mine.ID, "unit"), node(mine.ID, "property")
	at := p.Config.Anchor

	for name, edge := range map[string]db.Values{
		"dangling":       {"edge_type": "PART_OF", "src_type": "unit", "src_id": int64(-1), "dst_type": "property", "dst_id": property},
		"cross-tenant":   {"edge_type": "PART_OF", "src_type": "unit", "src_id": unit, "dst_type": "property", "dst_id": node(theirs.ID, "property")},
		"wrong shape":    {"edge_type": "PART_OF", "src_type": "property", "src_id": property, "dst_type": "unit", "dst_id": unit},
		"ends too early": {"edge_type": "PART_OF", "src_type": "unit", "src_id": unit, "dst_type": "property", "dst_id": property, "ended_at": at.AddDate(-1, 0, 0)},
	} {
		edge["org_id"], edge["occurred_at"] = mine.ID, at
		err := db.Transaction(client.Context(), func(ctx context.Context) error {
			return db.Table("graph_edges").Insert(ctx, edge)
		})
		if err == nil {
			t.Errorf("%s: the database accepted the edge", name)
		}
	}
}
