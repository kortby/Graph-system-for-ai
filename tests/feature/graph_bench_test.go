package feature_test

import (
	"testing"

	"app/graph"
	"app/portfolio"
	"app/tests"
)

func BenchmarkGraph(b *testing.B) {
	client := tests.New(b)
	p, err := portfolio.Generate(portfolio.DefaultConfig())
	if err != nil {
		b.Fatal(err)
	}
	org := seededOrganization(b, client, p)
	snapshot, err := graph.Load(client.Context(), org.ID)
	if err != nil {
		b.Fatal(err)
	}
	view := snapshot.At(org.ClockAt)

	b.Run("Load", func(b *testing.B) {
		for b.Loop() {
			if _, err := graph.Load(client.Context(), org.ID); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("Analyze", func(b *testing.B) {
		for b.Loop() {
			if _, err := view.Analyze(client.Context()); err != nil {
				b.Fatal(err)
			}
		}
	})
}
