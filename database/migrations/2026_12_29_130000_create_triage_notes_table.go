package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTriageNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "triage_notes", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("org_id")
		belongsTo(table, "ticket_id", "tickets")
		table.TimestampTZ("as_of")
		table.BigInteger("graph_version").Default(0)
		table.Enum("status", "pending", "ready", "failed").Default("pending")
		table.Enum("source", "ai", "rules").Nullable()
		table.JSONB("body").Nullable()
		table.String("model").Nullable()
		table.String("fallback_reason").Nullable()
		table.Timestamps()
	})
}
