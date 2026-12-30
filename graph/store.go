package graph

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"go.laravel.com/db"
)

type Loader func(ctx context.Context, orgID int64) (*Snapshot, error)

// Store caches the latest snapshot of each organization's graph. It compares
// versions with the database on every read, so a write in any process shows on
// the next read here.
type Store struct {
	load    Loader
	version func(ctx context.Context, orgID int64) (int64, error)

	mu      sync.Mutex
	entries map[int64]*entry
}

type entry struct {
	snapshot atomic.Pointer[Snapshot]
	gate     chan struct{}
}

func NewStore(load Loader) *Store {
	return &Store{load: load, version: currentVersion, entries: map[int64]*entry{}}
}

func (s *Store) Snapshot(ctx context.Context, orgID int64) (*Snapshot, error) {
	e := s.entry(orgID)
	if snapshot, err := s.fresh(ctx, e, orgID); snapshot != nil || err != nil {
		return snapshot, err
	}

	// A caller in a transaction may hold the version row that the gate's owner
	// waits for, so it loads without queueing...
	if !db.InTransaction(ctx) {
		select {
		case e.gate <- struct{}{}:
			defer func() { <-e.gate }()
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		}
		if snapshot, err := s.fresh(ctx, e, orgID); snapshot != nil || err != nil {
			return snapshot, err
		}
	}

	snapshot, err := s.load(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("refresh graph of organization %d: %w", orgID, err)
	}
	e.snapshot.Store(snapshot)

	return snapshot, nil
}

// fresh returns the cached snapshot, or nil when the database has moved on.
func (s *Store) fresh(ctx context.Context, e *entry, orgID int64) (*Snapshot, error) {
	version, err := s.version(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("check graph version of organization %d: %w", orgID, err)
	}
	if cached := e.snapshot.Load(); cached != nil && cached.Version == version {
		return cached, nil
	}

	return nil, nil
}

func (s *Store) entry(orgID int64) *entry {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.entries[orgID]
	if !ok {
		e = &entry{gate: make(chan struct{}, 1)}
		s.entries[orgID] = e
	}

	return e
}
