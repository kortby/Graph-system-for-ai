package graph

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
)

type nodeRow struct {
	NodeType   NodeKind
	NodeID     int64
	Ref        string
	Label      string
	OccurredAt time.Time
}

type ticketRow struct {
	ID               int64
	Category         string
	Severity         int
	Description      string
	AssignedVendorID *int64
	AssignedAt       *time.Time
	ResolvedAt       *time.Time
}

type vendorRow struct {
	ID    int64
	Trade string
}

type edgeRow struct {
	EdgeType   EdgeKind
	SrcType    NodeKind
	SrcID      int64
	DstType    NodeKind
	DstID      int64
	OccurredAt time.Time
	EndedAt    *time.Time
}

// Load reads one organization's graph from PostgreSQL.
func Load(ctx context.Context, orgID int64) (*Snapshot, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*Snapshot, error) {
		// Writers update this row before they commit, so holding it keeps the
		// queries below on one version...
		version, err := lockedVersion(ctx, orgID)
		if err != nil {
			return nil, fmt.Errorf("read graph version: %w", err)
		}

		rows, err := db.Select[nodeRow](ctx, "select node_type, node_id, ref, label, occurred_at from graph_nodes where org_id = ?", orgID)
		if err != nil {
			return nil, fmt.Errorf("load graph nodes: %w", err)
		}
		tickets, err := db.Select[ticketRow](ctx, `select id, category, severity, description, assigned_vendor_id, assigned_at, resolved_at
			from tickets where org_id = ?`, orgID)
		if err != nil {
			return nil, fmt.Errorf("load ticket facts: %w", err)
		}
		vendors, err := db.Select[vendorRow](ctx, "select id, trade from vendors where org_id = ?", orgID)
		if err != nil {
			return nil, fmt.Errorf("load vendor facts: %w", err)
		}

		links, err := db.Select[edgeRow](ctx, `select edge_type, src_type, src_id, dst_type, dst_id, occurred_at, ended_at
			from graph_edges where org_id = ?`, orgID)
		if err != nil {
			return nil, fmt.Errorf("load graph edges: %w", err)
		}

		facts := make(map[int64]*TicketFacts, len(tickets))
		for _, row := range tickets {
			facts[row.ID] = &TicketFacts{row.Category, row.Severity, row.Description, row.AssignedVendorID, utc(row.AssignedAt), utc(row.ResolvedAt)}
		}
		trades := make(map[int64]string, len(vendors))
		for _, row := range vendors {
			trades[row.ID] = row.Trade
		}

		nodes := make([]Node, len(rows))
		for i, row := range rows {
			nodes[i] = Node{Key: NodeKey{row.NodeType, row.NodeID}, Ref: row.Ref, Label: row.Label, At: row.OccurredAt.UTC()}
			switch row.NodeType {
			case Ticket:
				nodes[i].Ticket = facts[row.NodeID]
			case Vendor:
				nodes[i].Trade = trades[row.NodeID]
			}
		}
		edges := make([]Edge, len(links))
		for i, row := range links {
			edges[i] = Edge{row.EdgeType, NodeKey{row.SrcType, row.SrcID}, NodeKey{row.DstType, row.DstID}, row.OccurredAt.UTC(), utc(row.EndedAt)}
		}

		return New(orgID, version, nodes, edges)
	})
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}

	return new(t.UTC())
}

// currentVersion returns 0 for an organization that has no graph yet.
func currentVersion(ctx context.Context, orgID int64) (int64, error) {
	return firstVersion(db.Select[int64](ctx, "select version from graph_versions where org_id = ?", orgID))
}

func lockedVersion(ctx context.Context, orgID int64) (int64, error) {
	return firstVersion(db.Select[int64](ctx, "select version from graph_versions where org_id = ? for share", orgID))
}

func firstVersion(versions []int64, err error) (int64, error) {
	if err != nil || len(versions) == 0 {
		return 0, err
	}

	return versions[0], nil
}
