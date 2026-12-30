package seeders

import (
	"context"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

const developmentPassword = "Password1234"

func admin(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "portfolio"); err != nil {
		return err
	}

	return seedUser(ctx, mainOrganization, "Admin", "admin@test.com")
}

// seedUser creates a login, or resets it to the development password.
func seedUser(ctx context.Context, organization, name, email string) error {
	if config.From(ctx).App.Env == "production" {
		return errors.New("seeders: refusing to create a login with a known password in production")
	}

	org, err := model.Query[models.Organization]().WhereEq("name", organization).First(ctx)
	if err != nil {
		return err
	}
	password, err := hash.Make(ctx, developmentPassword)
	if err != nil {
		return err
	}

	_, _, err = model.UpdateOrCreate[models.User](ctx,
		db.Values{"email": email},
		db.Values{"name": name, "password": password, "org_id": org.ID},
	)

	return err
}
