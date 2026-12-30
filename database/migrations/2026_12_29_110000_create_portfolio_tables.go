package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPortfolioTables(ctx context.Context) error {
	tables := []struct {
		name   string
		define func(table *schema.Blueprint)
	}{
		{"properties", func(table *schema.Blueprint) {
			table.String("name")
			table.String("address")
			table.Integer("built_year")
			table.TimestampTZ("acquired_at")
		}},
		{"units", func(table *schema.Blueprint) {
			belongsTo(table, "property_id", "properties")
			table.String("label")
			table.Integer("bedrooms")
			table.TimestampTZ("added_at")
		}},
		{"tenants", func(table *schema.Blueprint) {
			table.String("name")
			table.TimestampTZ("joined_at")
		}},
		{"leases", func(table *schema.Blueprint) {
			belongsTo(table, "unit_id", "units")
			table.TimestampTZ("starts_at")
			table.TimestampTZ("ends_at").Nullable()
			table.BigInteger("rent_cents")
			table.Check("leases_period_check", "ends_at > starts_at")
		}},
		{"vendors", func(table *schema.Blueprint) {
			table.String("name")
			table.String("trade")
			table.TimestampTZ("onboarded_at")
		}},
		{"tickets", func(table *schema.Blueprint) {
			belongsTo(table, "unit_id", "units")
			table.String("category")
			table.SmallInteger("severity")
			table.String("title")
			table.Text("description")
			table.TimestampTZ("opened_at")
			table.BigInteger("assigned_vendor_id").Nullable()
			table.TimestampTZ("assigned_at").Nullable()
			table.TimestampTZ("resolved_at").Nullable()
			table.Foreign("org_id", "assigned_vendor_id").References("vendors", "org_id", "id")
			table.Check("tickets_severity_check", "severity between 1 and 5")
			table.Check("tickets_assignment_check", "(assigned_vendor_id is null) = (assigned_at is null) and assigned_at >= opened_at")
			table.Check("tickets_resolution_check", "resolved_at is null or (assigned_at is not null and resolved_at >= assigned_at)")
		}},
	}

	for _, t := range tables {
		err := schema.Create(ctx, t.name, func(table *schema.Blueprint) {
			table.ID()
			table.ForeignID("org_id").References("organizations").CascadeOnDelete()
			table.String("ref")
			t.define(table)
			table.Unique("org_id", "id")
			table.Unique("org_id", "ref")
		})
		if err != nil {
			return err
		}
	}

	err := schema.Create(ctx, "lease_tenant", func(table *schema.Blueprint) {
		table.BigInteger("org_id")
		belongsTo(table, "lease_id", "leases")
		belongsTo(table, "tenant_id", "tenants")
		table.TimestampTZ("signed_at")
		table.Primary("org_id", "lease_id", "tenant_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "property_vendor", func(table *schema.Blueprint) {
		table.BigInteger("org_id")
		belongsTo(table, "property_id", "properties")
		belongsTo(table, "vendor_id", "vendors")
		table.TimestampTZ("starts_at")
		table.TimestampTZ("ends_at").Nullable()
		table.Primary("org_id", "property_id", "vendor_id", "starts_at")
		table.Check("property_vendor_period_check", "ends_at > starts_at")
	})
}

// belongsTo keys a child on (org_id, id), so a row can't point at another
// organization's parent.
func belongsTo(table *schema.Blueprint, column, parent string) {
	table.BigInteger(column)
	table.Foreign("org_id", column).References(parent, "org_id", "id").CascadeOnDelete()
	table.Index("org_id", column)
}
