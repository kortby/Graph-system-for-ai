package portfolio

import (
	"cmp"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

const day = 24 * time.Hour

type Config struct {
	Seed                                uint64
	Anchor                              time.Time
	Properties, Units, Tickets, Vendors int
}

func DefaultConfig() Config {
	return Config{
		Seed:       42,
		Anchor:     time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		Properties: 50,
		Units:      500,
		Tickets:    1200,
		Vendors:    40,
	}
}

func (c Config) validate() error {
	switch {
	case c.Anchor.IsZero():
		return errors.New("portfolio: an anchor date is required")
	case c.Properties < 1:
		return errors.New("portfolio: at least one property is required")
	case c.Units < 5*c.Properties:
		return errors.New("portfolio: at least five units per property are required")
	case c.Vendors < 2*len(Categories):
		return fmt.Errorf("portfolio: at least %d vendors are required", 2*len(Categories))
	case c.Tickets < 20:
		return errors.New("portfolio: at least twenty tickets are required")
	}

	return nil
}

// Generate builds the same portfolio every time for the same config. It reads
// no clock and no global randomness.
func Generate(cfg Config) (Portfolio, error) {
	if err := cfg.validate(); err != nil {
		return Portfolio{}, err
	}

	g := &generator{rng: rand.New(rand.NewPCG(cfg.Seed, 0x70726f7073)), p: Portfolio{Config: cfg}}
	g.properties()
	g.units()
	g.leases()
	g.vendors()
	g.contracts()
	if err := g.tickets(); err != nil {
		return Portfolio{}, err
	}

	return g.p, nil
}

type generator struct {
	rng *rand.Rand
	p   Portfolio
}

func (g *generator) properties() {
	for i := range g.p.Config.Properties {
		street := g.pick(streets)
		g.p.Properties = append(g.p.Properties, Property{
			Ref:        fmt.Sprintf("P-%03d", i+1),
			Name:       street + " " + g.pick(buildings),
			Address:    fmt.Sprintf("%d %s Street", 10+g.rng.IntN(980), street),
			BuiltYear:  1925 + g.rng.IntN(95),
			AcquiredAt: g.daysAgo(1000, 1800),
		})
	}
}

func (g *generator) units() {
	perProperty := make([]int, g.p.Config.Properties)
	for i := range g.p.Config.Units {
		property := i % g.p.Config.Properties
		if i >= 5*g.p.Config.Properties {
			property = g.rng.IntN(g.p.Config.Properties)
		}
		n := perProperty[property]
		perProperty[property]++

		g.p.Units = append(g.p.Units, Unit{
			Ref:      fmt.Sprintf("U-%04d", i+1),
			Property: property,
			Label:    fmt.Sprintf("%d%c", n/4+1, 'A'+rune(n%4)),
			Bedrooms: g.rng.IntN(4),
			AddedAt:  g.p.Properties[property].AcquiredAt,
		})
	}
}

func (g *generator) leases() {
	for unit := range g.p.Units {
		start := g.daysAgo(420, 900)
		for start.Before(g.p.Config.Anchor) {
			lease := Lease{
				Ref:       fmt.Sprintf("L-%04d", len(g.p.Leases)+1),
				Unit:      unit,
				StartsAt:  start,
				EndsAt:    start.Add(time.Duration(365+g.rng.IntN(2)*180) * day),
				RentCents: int64(90000 + 45000*g.p.Units[unit].Bedrooms + 1000*g.rng.IntN(300)),
			}
			for range 1 + g.rng.IntN(2) {
				lease.Tenants = append(lease.Tenants, len(g.p.Tenants))
				g.p.Tenants = append(g.p.Tenants, Tenant{
					Ref:      fmt.Sprintf("T-%04d", len(g.p.Tenants)+1),
					Name:     g.pick(firstNames) + " " + g.pick(lastNames),
					JoinedAt: start,
				})
			}
			g.p.Leases = append(g.p.Leases, lease)
			start = lease.EndsAt.Add(time.Duration(5+g.rng.IntN(45)) * day)
		}
	}
}

func (g *generator) vendors() {
	for i := range g.p.Config.Vendors {
		vendor := Vendor{
			Ref:         fmt.Sprintf("V-%03d", i+1),
			Name:        g.pick(lastNames) + " " + g.pick(companies),
			Trade:       Categories[i%len(Categories)],
			OnboardedAt: g.daysAgo(950, 990),
		}
		g.p.Vendors = append(g.p.Vendors, vendor)

		if i < 3 {
			g.p.Planted.WeakVendors = append(g.p.Planted.WeakVendors, vendor.Ref)
		}
	}
}

// contracts gives every property two vendors per trade. The first contract
// never ends, so a ticket always has someone to go to.
func (g *generator) contracts() {
	for property := range g.p.Properties {
		for trade := range Categories {
			var candidates []int
			for vendor := trade; vendor < len(g.p.Vendors); vendor += len(Categories) {
				candidates = append(candidates, vendor)
			}
			g.rng.Shuffle(len(candidates), func(i, j int) {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			})

			for n, vendor := range candidates[:2] {
				contract := Contract{Property: property, Vendor: vendor, StartsAt: g.daysAgo(500, 900)}
				if n == 1 && g.rng.IntN(4) == 0 {
					contract.EndsAt = new(g.daysAgo(10, 300))
				}
				g.p.Contracts = append(g.p.Contracts, contract)
			}
		}
	}
}

func (g *generator) tickets() error {
	if err := g.plantRecurring(max(1, g.p.Config.Tickets/150)); err != nil {
		return err
	}
	g.plantClusters(max(1, g.p.Config.Tickets/400))

	for len(g.p.Tickets) < g.p.Config.Tickets {
		g.open(g.rng.IntN(len(g.p.Units)), g.pick(Categories), g.between(g.daysAgo(365, 365), g.p.Config.Anchor), 1+g.rng.IntN(5))
	}

	slices.SortStableFunc(g.p.Tickets, func(a, b Ticket) int { return a.OpenedAt.Compare(b.OpenedAt) })
	for i := range g.p.Tickets {
		g.p.Tickets[i].Ref = fmt.Sprintf("K-%05d", i+1)
	}

	return nil
}

// plantRecurring files four tickets of one category on one unit in a month,
// all while the same lease is running.
func (g *generator) plantRecurring(count int) error {
	for _, i := range g.rng.Perm(len(g.p.Leases)) {
		if len(g.p.Planted.RecurringUnits) == count {
			return nil
		}

		lease := g.p.Leases[i]
		start := g.daysAgo(40, 100)
		if lease.StartsAt.After(start) || lease.EndsAt.Before(start.Add(30*day)) {
			continue
		}

		category := g.pick(Categories)
		for n := range 4 {
			opened := start.Add(time.Duration(n)*9*day + time.Duration(g.rng.IntN(48))*time.Hour)
			g.open(lease.Unit, category, opened, 3+g.rng.IntN(3))
		}
		g.p.Planted.RecurringUnits = append(g.p.Planted.RecurringUnits, Pattern{g.p.Units[lease.Unit].Ref, category})
	}
	if len(g.p.Planted.RecurringUnits) < count {
		return errors.New("portfolio: too few running leases to plant recurring tickets")
	}

	return nil
}

// plantClusters files one category across five units of a property in two weeks.
func (g *generator) plantClusters(count int) {
	for _, property := range g.rng.Perm(len(g.p.Properties))[:min(count, len(g.p.Properties))] {
		category := g.pick(Categories)
		start := g.daysAgo(20, 80)

		planted := 0
		for unit := range g.p.Units {
			if g.p.Units[unit].Property == property && planted < 5 {
				g.open(unit, category, start.Add(time.Duration(g.rng.IntN(14*24))*time.Hour), 3+g.rng.IntN(3))
				planted++
			}
		}
		g.p.Planted.ClusterProperties = append(g.p.Planted.ClusterProperties, Pattern{g.p.Properties[property].Ref, category})
	}
}

func (g *generator) open(unit int, category string, opened time.Time, severity int) {
	text := g.pick(complaints[category])
	ticket := Ticket{
		Unit:        unit,
		Category:    category,
		Severity:    severity,
		Title:       text,
		Description: fmt.Sprintf("%s in unit %s. %s", text, g.p.Units[unit].Label, g.pick(details)),
		OpenedAt:    opened,
	}

	assigned := opened.Add(time.Duration(1+g.rng.IntN(36)) * time.Hour)
	if vendor, ok := g.contractor(unit, category, assigned); ok && !assigned.After(g.p.Config.Anchor) {
		ticket.Vendor, ticket.AssignedAt = &vendor, &assigned

		completes, hours := 96, 6+g.rng.IntN(90)
		if vendor < len(g.p.Planted.WeakVendors) {
			completes, hours = 50, 120+g.rng.IntN(300)
		}
		resolved := assigned.Add(time.Duration(hours) * time.Hour)
		if g.rng.IntN(100) < completes && !resolved.After(g.p.Config.Anchor) {
			ticket.ResolvedAt = &resolved
		}
	}

	g.p.Tickets = append(g.p.Tickets, ticket)
}

func (g *generator) contractor(unit int, trade string, at time.Time) (int, bool) {
	var active []int
	for _, c := range g.p.Contracts {
		if c.Property == g.p.Units[unit].Property && g.p.Vendors[c.Vendor].Trade == trade && (c.EndsAt == nil || c.EndsAt.After(at)) {
			active = append(active, c.Vendor)
		}
	}
	if len(active) == 0 {
		return 0, false
	}

	return g.pick(active), true
}

func (g *generator) pick[T any](from []T) T {
	return from[g.rng.IntN(len(from))]
}

func (g *generator) daysAgo(least, most int) time.Time {
	return g.p.Config.Anchor.Add(-time.Duration(least+g.rng.IntN(cmp.Or(most-least, 1))) * day)
}

func (g *generator) between(from, to time.Time) time.Time {
	return from.Add(time.Duration(g.rng.Int64N(int64(to.Sub(from)/time.Minute))) * time.Minute)
}
