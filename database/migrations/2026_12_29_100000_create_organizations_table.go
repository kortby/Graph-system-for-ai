package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrganizationsTable(ctx context.Context) error {
	err := schema.Create(ctx, "organizations", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Boolean("is_synthetic").Default(false)
		table.BigInteger("seed").Default(0)
		table.TimestampTZ("clock_at")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.ForeignID("org_id").Nullable().References("organizations").NullOnDelete()
	})
}
