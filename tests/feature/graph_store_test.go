package feature_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/task"

	"app/database/factories"
	"app/graph"
	"app/models"
	"app/portfolio"
	"app/services"
	"app/tests"
)

func TestTheEngineFindsWhatTheGeneratorPlanted(t *testing.T) {
	client := tests.New(t)
	p, err := portfolio.Generate(portfolio.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	org := seededOrganization(t, client, p)
	snapshot, err := services.From(client.Context()).Graph.Snapshot(client.Context(), org.ID)
	if err != nil {
		t.Fatal(err)
	}
	analysis, err := snapshot.At(org.ClockAt).Analyze(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	found := map[graph.MotifKind][]portfolio.Pattern{}
	for _, motif := range analysis.Motifs {
		node, _ := analysis.Node(motif.Shared[0])
		found[motif.Kind] = append(found[motif.Kind], portfolio.Pattern{Ref: node.Ref, Category: motif.Category})
	}
	for kind, planted := range map[graph.MotifKind][]portfolio.Pattern{graph.Recurring: p.Planted.RecurringUnits, graph.Cluster: p.Planted.ClusterProperties} {
		for _, pattern := range planted {
			if !slices.Contains(found[kind], pattern) {
				t.Errorf("missed the planted %s pattern %v", kind, pattern)
			}
		}
		t.Logf("%s: planted %d, found %d", kind, len(planted), len(found[kind]))
	}

	vendors := analysis.Vendors()
	for _, vendor := range vendors[:len(vendors)-len(p.Planted.WeakVendors)] {
		if slices.Contains(p.Planted.WeakVendors, vendor.Ref) {
			t.Errorf("weak vendor %s isn't at the bottom of the ranking", vendor.Ref)
		}
	}
}

func TestAWriteShowsOnTheNextReadOfEveryStore(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	org := seededOrganization(t, client, smallPortfolio(t))
	server, worker := graph.NewStore(graph.Load), graph.NewStore(graph.Load)
	read := func(store *graph.Store) *graph.Snapshot {
		snapshot, err := store.Snapshot(ctx, org.ID)
		if err != nil {
			t.Fatal(err)
		}

		return snapshot
	}

	first := read(server)
	if read(server) != first {
		t.Error("an unchanged graph was rebuilt")
	}
	read(worker)

	if err := graph.Project(ctx, org.ID); err != nil {
		t.Fatal(err)
	}
	if read(server).Version == first.Version || read(worker).Version != read(server).Version {
		t.Error("a store served a stale graph")
	}
}

func TestARolledBackWriteIsForgotten(t *testing.T) {
	client := tests.New(t)
	org := seededOrganization(t, client, smallPortfolio(t))
	store := graph.NewStore(graph.Load)
	undo := errors.New("undo")

	var abandoned int64
	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		if _, err := db.Table("tickets").WhereEq("org_id", org.ID).Delete(ctx); err != nil {
			return err
		}
		if err := graph.Project(ctx, org.ID); err != nil {
			return err
		}
		snapshot, err := store.Snapshot(ctx, org.ID)
		if err != nil {
			return err
		}
		abandoned = snapshot.Version

		return undo
	})
	if !errors.Is(err, undo) {
		t.Fatal(err)
	}

	snapshot, err := store.Snapshot(client.Context(), org.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Version == abandoned || snapshot.At(org.ClockAt).Stats().Nodes[graph.Ticket] != 60 {
		t.Error("the store kept the graph of a rolled-back write")
	}
}

func TestAnOrganizationsGraphHoldsOnlyItsOwnNodes(t *testing.T) {
	client := tests.New(t)
	mine, theirs := seededOrganization(t, client, smallPortfolio(t)), seededOrganization(t, client, smallPortfolio(t))
	store := services.From(client.Context()).Graph
	a, err := store.Snapshot(client.Context(), mine.ID)
	if err != nil {
		t.Fatal(err)
	}
	b, err := store.Snapshot(client.Context(), theirs.ID)
	if err != nil {
		t.Fatal(err)
	}

	for node := range b.At(theirs.ClockAt).Nodes() {
		if _, ok := a.At(mine.ClockAt).Node(node.Key); ok {
			t.Fatalf("%s is in both graphs", node.Key)
		}
	}
}

func TestAnOrganizationWithoutAPortfolioHasAnEmptyGraph(t *testing.T) {
	client := tests.New(t)
	org := client.Create(factories.Organization)
	snapshot, err := services.From(client.Context()).Graph.Snapshot(client.Context(), org.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stats := snapshot.At(org.ClockAt).Stats(); len(stats.Nodes) != 0 {
		t.Errorf("got %v", stats)
	}
}

// This test commits, because a torn read needs a writer on another connection.
func TestLoadingDuringWritesNeverMixesVersions(t *testing.T) {
	client := tests.New(t)
	ctx := db.Outside(client.Context())
	small := smallPortfolio(t)
	cfg := small.Config
	cfg.Tickets = 90
	large, err := portfolio.Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}

	org, err := factories.Organization.Create(ctx, func(org *models.Organization) { org.Name = "Torn read " + t.Name() })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Table("organizations").WhereEq("id", org.ID).Delete(context.WithoutCancel(ctx)); err != nil {
			t.Error(err)
		}
	})
	if err := portfolio.Replace(ctx, org.ID, small); err != nil {
		t.Fatal(err)
	}

	store := graph.NewStore(graph.Load)
	read := func(ctx context.Context) error {
		for range 40 {
			snapshot, err := store.Snapshot(ctx, org.ID)
			if err != nil {
				return err
			}
			stats := snapshot.At(cfg.Anchor).Stats()
			if tickets := stats.Nodes[graph.Ticket]; tickets != stats.Edges[graph.On] || (tickets != 60 && tickets != 90) {
				return errors.New("a snapshot mixes two versions")
			}
		}

		return nil
	}
	err = task.Run(ctx, read, read, read, func(ctx context.Context) error {
		for i := range 10 {
			if err := portfolio.Replace(ctx, org.ID, []portfolio.Portfolio{large, small}[i%2]); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
