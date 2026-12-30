package portfolio

import (
	"testing"
	"time"
)

func TestTheSameSeedGeneratesTheSamePortfolio(t *testing.T) {
	first, second := generate(t, DefaultConfig()), generate(t, DefaultConfig())
	if first.Fingerprint() != second.Fingerprint() {
		t.Error("the same seed generated two portfolios")
	}

	other := DefaultConfig()
	other.Seed++
	if generate(t, other).Fingerprint() == first.Fingerprint() {
		t.Error("two seeds generated the same portfolio")
	}
}

func TestThePortfolioHasTheRequestedSize(t *testing.T) {
	p := generate(t, DefaultConfig())

	got := []int{len(p.Properties), len(p.Units), len(p.Tickets), len(p.Vendors)}
	for i, want := range []int{50, 500, 1200, 40} {
		if got[i] != want {
			t.Errorf("got sizes %v, want 50 500 1200 40", got)
		}
	}
	if len(p.Planted.RecurringUnits) != 8 || len(p.Planted.ClusterProperties) != 3 || len(p.Planted.WeakVendors) != 3 {
		t.Errorf("unexpected planted patterns: %+v", p.Planted)
	}
}

func TestEventsHappenInOrder(t *testing.T) {
	for seed := range uint64(20) {
		cfg := DefaultConfig()
		cfg.Seed = seed
		p := generate(t, cfg)

		for _, ticket := range p.Tickets {
			latest := ticket.OpenedAt
			for _, at := range []*time.Time{ticket.AssignedAt, ticket.ResolvedAt} {
				if at != nil {
					if at.Before(latest) {
						t.Fatalf("seed %d: %s goes back in time", seed, ticket.Ref)
					}
					latest = *at
				}
			}
			if latest.After(cfg.Anchor) || ticket.OpenedAt.Before(p.Units[ticket.Unit].AddedAt) {
				t.Fatalf("seed %d: %s is outside its unit's history", seed, ticket.Ref)
			}
		}
		for _, c := range p.Contracts {
			if c.StartsAt.Before(p.Vendors[c.Vendor].OnboardedAt) || c.StartsAt.Before(p.Properties[c.Property].AcquiredAt) {
				t.Fatalf("seed %d: a contract starts before its vendor or property exists", seed)
			}
		}
	}
}

func TestInvalidConfigsAreRejected(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"no anchor":     func(c *Config) { c.Anchor = time.Time{} },
		"no properties": func(c *Config) { c.Properties = 0 },
		"few units":     func(c *Config) { c.Units = 10 },
		"few vendors":   func(c *Config) { c.Vendors = 3 },
		"few tickets":   func(c *Config) { c.Tickets = 1 },
	} {
		cfg := DefaultConfig()
		change(&cfg)
		if _, err := Generate(cfg); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func generate(t *testing.T, cfg Config) Portfolio {
	t.Helper()
	p, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}

	return p
}
