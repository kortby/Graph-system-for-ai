// Package graph keeps each organization's portfolio as an in-memory property
// graph and answers structural questions about it at a point in time.
package graph

import (
	"cmp"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type NodeKind string

const (
	Property NodeKind = "property"
	Unit     NodeKind = "unit"
	Tenant   NodeKind = "tenant"
	Lease    NodeKind = "lease"
	Ticket   NodeKind = "ticket"
	Vendor   NodeKind = "vendor"
)

type EdgeKind string

const (
	PartOf   EdgeKind = "PART_OF"
	Signs    EdgeKind = "SIGNS"
	For      EdgeKind = "FOR"
	On       EdgeKind = "ON"
	Resolved EdgeKind = "RESOLVED"
	Serves   EdgeKind = "SERVES"
)

// ErrNodeNotFound means a node doesn't exist in the graph at the view's time.
var ErrNodeNotFound = errors.New("graph: node not found")

// NodeKey identifies a node within one organization. IDs repeat across kinds.
type NodeKey struct {
	Kind NodeKind
	ID   int64
}

func (k NodeKey) String() string { return string(k.Kind) + ":" + strconv.FormatInt(k.ID, 10) }

func (k NodeKey) MarshalText() ([]byte, error) { return []byte(k.String()), nil }

func (k *NodeKey) UnmarshalText(text []byte) error {
	kind, id, _ := strings.Cut(string(text), ":")
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("graph: invalid node key %q", text)
	}
	*k = NodeKey{NodeKind(kind), n}

	return nil
}

func compareKeys(a, b NodeKey) int {
	return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.ID, b.ID))
}

type Node struct {
	Key    NodeKey      `json:"key"`
	Ref    string       `json:"ref"`
	Label  string       `json:"label"`
	At     time.Time    `json:"at"`
	Ticket *TicketFacts `json:"ticket,omitzero"`
	Trade  string       `json:"trade,omitzero"`
}

type TicketFacts struct {
	Category    string     `json:"category"`
	Severity    int        `json:"severity"`
	Description string     `json:"description"`
	VendorID    *int64     `json:"vendor_id"`
	AssignedAt  *time.Time `json:"assigned_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
}

// asOf hides what hadn't happened to the ticket yet at t.
func (f TicketFacts) asOf(t time.Time) TicketFacts {
	if f.AssignedAt != nil && f.AssignedAt.After(t) {
		f.VendorID, f.AssignedAt = nil, nil
	}
	if f.ResolvedAt != nil && f.ResolvedAt.After(t) {
		f.ResolvedAt = nil
	}

	return f
}

type Edge struct {
	Kind  EdgeKind   `json:"kind"`
	From  NodeKey    `json:"from"`
	To    NodeKey    `json:"to"`
	At    time.Time  `json:"at"`
	Ended *time.Time `json:"ended"`
}

func (e Edge) other(k NodeKey) NodeKey {
	if e.From == k {
		return e.To
	}

	return e.From
}

func (e Edge) activeAt(t time.Time) bool {
	return !e.At.After(t) && (e.Ended == nil || e.Ended.After(t))
}
