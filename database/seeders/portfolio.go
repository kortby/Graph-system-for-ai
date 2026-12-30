package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/portfolio"
)

const (
	mainOrganization  = "Northside Rentals"
	otherOrganization = "Southside Rentals"
)

func portfolios(ctx context.Context) error {
	if err := seedPortfolio(ctx, mainOrganization, portfolio.DefaultConfig()); err != nil {
		return err
	}

	// A second organization makes a tenancy leak visible during development...
	small := portfolio.DefaultConfig()
	small.Seed, small.Properties, small.Units, small.Tickets, small.Vendors = 7, 4, 30, 60, 12
	if err := seedPortfolio(ctx, otherOrganization, small); err != nil {
		return err
	}

	return seedUser(ctx, otherOrganization, "Southside manager", "southside@test.com")
}

func seedPortfolio(ctx context.Context, name string, cfg portfolio.Config) error {
	p, err := portfolio.Generate(cfg)
	if err != nil {
		return err
	}

	org, _, err := model.FirstOrCreate[models.Organization](ctx,
		db.Values{"name": name},
		db.Values{"is_synthetic": true, "clock_at": cfg.Anchor},
	)
	if err != nil {
		return err
	}

	return portfolio.Replace(ctx, org.ID, p)
}
