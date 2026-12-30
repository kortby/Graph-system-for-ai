package portfolio

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/graph"
)

// Replace swaps an organization's whole portfolio for p and projects its graph,
// all in one transaction.
func Replace(ctx context.Context, orgID int64, p Portfolio) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("organizations").WhereEq("id", orgID).LockForUpdate().Value[int64](ctx, "id"); err != nil {
			return err
		}

		// Properties take their units, leases and tickets with them...
		for _, table := range []string{"properties", "tenants", "vendors"} {
			if _, err := db.Table(table).WhereEq("org_id", orgID).Delete(ctx); err != nil {
				return err
			}
		}

		if err := insertAll(ctx, orgID, p); err != nil {
			return err
		}

		_, err := db.Table("organizations").WhereEq("id", orgID).Update(ctx, db.Values{
			"seed":       int64(p.Config.Seed),
			"clock_at":   p.Config.Anchor,
			"updated_at": date.Now(ctx),
		})
		if err != nil {
			return err
		}

		return graph.Project(ctx, orgID)
	})
}

func insertAll(ctx context.Context, orgID int64, p Portfolio) error {
	properties, err := insert(ctx, orgID, "properties", p.Properties, func(row Property) db.Values {
		return db.Values{"ref": row.Ref, "name": row.Name, "address": row.Address, "built_year": row.BuiltYear, "acquired_at": row.AcquiredAt}
	})
	if err != nil {
		return err
	}

	units, err := insert(ctx, orgID, "units", p.Units, func(row Unit) db.Values {
		return db.Values{"ref": row.Ref, "property_id": properties[row.Property], "label": row.Label, "bedrooms": row.Bedrooms, "added_at": row.AddedAt}
	})
	if err != nil {
		return err
	}

	tenants, err := insert(ctx, orgID, "tenants", p.Tenants, func(row Tenant) db.Values {
		return db.Values{"ref": row.Ref, "name": row.Name, "joined_at": row.JoinedAt}
	})
	if err != nil {
		return err
	}

	leases, err := insert(ctx, orgID, "leases", p.Leases, func(row Lease) db.Values {
		return db.Values{"ref": row.Ref, "unit_id": units[row.Unit], "starts_at": row.StartsAt, "ends_at": row.EndsAt, "rent_cents": row.RentCents}
	})
	if err != nil {
		return err
	}

	vendors, err := insert(ctx, orgID, "vendors", p.Vendors, func(row Vendor) db.Values {
		return db.Values{"ref": row.Ref, "name": row.Name, "trade": row.Trade, "onboarded_at": row.OnboardedAt}
	})
	if err != nil {
		return err
	}

	_, err = insert(ctx, orgID, "tickets", p.Tickets, func(row Ticket) db.Values {
		values := db.Values{
			"ref": row.Ref, "unit_id": units[row.Unit], "category": row.Category, "severity": row.Severity,
			"title": row.Title, "description": row.Description, "opened_at": row.OpenedAt,
			"assigned_vendor_id": nil, "assigned_at": row.AssignedAt, "resolved_at": row.ResolvedAt,
		}
		if row.Vendor != nil {
			values["assigned_vendor_id"] = vendors[*row.Vendor]
		}

		return values
	})
	if err != nil {
		return err
	}

	var signatures, contracts []db.Values
	for i, lease := range p.Leases {
		for _, tenant := range lease.Tenants {
			signatures = append(signatures, db.Values{"org_id": orgID, "lease_id": leases[i], "tenant_id": tenants[tenant], "signed_at": lease.StartsAt})
		}
	}
	for _, c := range p.Contracts {
		contracts = append(contracts, db.Values{"org_id": orgID, "property_id": properties[c.Property], "vendor_id": vendors[c.Vendor], "starts_at": c.StartsAt, "ends_at": c.EndsAt})
	}
	if err := insertRows(ctx, "lease_tenant", signatures); err != nil {
		return err
	}

	return insertRows(ctx, "property_vendor", contracts)
}

// insert stores rows and returns their IDs in the order of rows.
func insert[T any](ctx context.Context, orgID int64, table string, rows []T, values func(T) db.Values) ([]int64, error) {
	all := make([]db.Values, len(rows))
	for i, row := range rows {
		all[i] = values(row)
		all[i]["org_id"] = orgID
	}
	if err := insertRows(ctx, table, all); err != nil {
		return nil, err
	}

	type stored struct {
		ID  int64
		Ref string
	}
	found, err := db.Table(table).Select("id", "ref").WhereEq("org_id", orgID).Get[stored](ctx)
	if err != nil {
		return nil, err
	}
	byRef := make(map[string]int64, len(found))
	for _, row := range found {
		byRef[row.Ref] = row.ID
	}

	ids := make([]int64, len(rows))
	for i := range all {
		ids[i] = byRef[all[i]["ref"].(string)]
	}

	return ids, nil
}

func insertRows(ctx context.Context, table string, rows []db.Values) error {
	for chunk := range slices.Chunk(rows, 500) {
		if err := db.Table(table).Insert(ctx, chunk...); err != nil {
			return fmt.Errorf("insert %s: %w", table, err)
		}
	}

	return nil
}
