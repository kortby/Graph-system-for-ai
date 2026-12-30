package graph

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

var projections = []string{
	"delete from graph_edges where org_id = ?",
	"delete from graph_nodes where org_id = ?",
	`insert into graph_nodes (org_id, node_type, node_id, ref, label, occurred_at)
	select org_id, 'property', id, ref, name, acquired_at from properties where org_id = ?`,
	`insert into graph_nodes (org_id, node_type, node_id, ref, label, occurred_at)
	select org_id, 'unit', id, ref, label, added_at from units where org_id = ?`,
	`insert into graph_nodes (org_id, node_type, node_id, ref, label, occurred_at)
	select org_id, 'tenant', id, ref, name, joined_at from tenants where org_id = ?`,
	`insert into graph_nodes (org_id, node_type, node_id, ref, label, occurred_at)
	select org_id, 'lease', id, ref, ref, starts_at from leases where org_id = ?`,
	`insert into graph_nodes (org_id, node_type, node_id, ref, label, occurred_at)
	select org_id, 'ticket', id, ref, title, opened_at from tickets where org_id = ?`,
	`insert into graph_nodes (org_id, node_type, node_id, ref, label, occurred_at)
	select org_id, 'vendor', id, ref, name, onboarded_at from vendors where org_id = ?`,
	`insert into graph_edges (org_id, edge_type, src_type, src_id, dst_type, dst_id, occurred_at)
	select org_id, 'PART_OF', 'unit', id, 'property', property_id, added_at from units where org_id = ?`,
	`insert into graph_edges (org_id, edge_type, src_type, src_id, dst_type, dst_id, occurred_at)
	select org_id, 'SIGNS', 'tenant', tenant_id, 'lease', lease_id, signed_at from lease_tenant where org_id = ?`,
	`insert into graph_edges (org_id, edge_type, src_type, src_id, dst_type, dst_id, occurred_at, ended_at)
	select org_id, 'FOR', 'lease', id, 'unit', unit_id, starts_at, ends_at from leases where org_id = ?`,
	`insert into graph_edges (org_id, edge_type, src_type, src_id, dst_type, dst_id, occurred_at)
	select org_id, 'ON', 'ticket', id, 'unit', unit_id, opened_at from tickets where org_id = ?`,
	`insert into graph_edges (org_id, edge_type, src_type, src_id, dst_type, dst_id, occurred_at)
	select org_id, 'RESOLVED', 'vendor', assigned_vendor_id, 'ticket', id, resolved_at
	from tickets where org_id = ? and resolved_at is not null`,
	`insert into graph_edges (org_id, edge_type, src_type, src_id, dst_type, dst_id, occurred_at, ended_at)
	select org_id, 'SERVES', 'vendor', vendor_id, 'property', property_id, starts_at, ends_at
	from property_vendor where org_id = ?`,
}

// Project rebuilds an organization's graph rows from its domain tables. Call it
// in the transaction that changed those tables.
func Project(ctx context.Context, orgID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// A sequence isn't rolled back, so a version can never name two graphs...
		_, err := db.Exec(ctx, `insert into graph_versions (org_id, version) values (?, nextval('graph_version_seq'))
			on conflict (org_id) do update set version = excluded.version`, orgID)
		if err != nil {
			return fmt.Errorf("advance graph version: %w", err)
		}

		for _, statement := range projections {
			if _, err := db.Exec(ctx, statement, orgID); err != nil {
				return fmt.Errorf("project graph: %w", err)
			}
		}

		return nil
	})
}
