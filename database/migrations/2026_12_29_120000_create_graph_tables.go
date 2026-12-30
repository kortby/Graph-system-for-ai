package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

const allowedEdges = `(edge_type, src_type, dst_type) in (
	('PART_OF', 'unit', 'property'),
	('SIGNS', 'tenant', 'lease'),
	('FOR', 'lease', 'unit'),
	('ON', 'ticket', 'unit'),
	('RESOLVED', 'vendor', 'ticket'),
	('SERVES', 'vendor', 'property')
)`

func createGraphTables(ctx context.Context) error {
	if _, err := db.Exec(ctx, "create sequence graph_version_seq"); err != nil {
		return err
	}

	err := schema.Create(ctx, "graph_versions", func(table *schema.Blueprint) {
		table.ForeignID("org_id").Primary().References("organizations").CascadeOnDelete()
		table.BigInteger("version")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "graph_nodes", func(table *schema.Blueprint) {
		table.ForeignID("org_id").References("organizations").CascadeOnDelete()
		table.Enum("node_type", "property", "unit", "tenant", "lease", "ticket", "vendor")
		table.BigInteger("node_id")
		table.String("ref")
		table.String("label")
		table.TimestampTZ("occurred_at")
		table.Primary("org_id", "node_type", "node_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "graph_edges", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("org_id")
		table.String("edge_type")
		table.String("src_type")
		table.BigInteger("src_id")
		table.String("dst_type")
		table.BigInteger("dst_id")
		table.TimestampTZ("occurred_at")
		table.TimestampTZ("ended_at").Nullable()

		table.Foreign("org_id", "src_type", "src_id").References("graph_nodes", "org_id", "node_type", "node_id").CascadeOnDelete()
		table.Foreign("org_id", "dst_type", "dst_id").References("graph_nodes", "org_id", "node_type", "node_id").CascadeOnDelete()
		table.Unique("org_id", "edge_type", "src_type", "src_id", "dst_type", "dst_id", "occurred_at").Name("graph_edges_identity_unique")
		table.Index("org_id", "src_type", "src_id")
		table.Index("org_id", "dst_type", "dst_id")
		table.Check("graph_edges_shape_check", allowedEdges)
		table.Check("graph_edges_period_check", "ended_at > occurred_at")
	})
}
