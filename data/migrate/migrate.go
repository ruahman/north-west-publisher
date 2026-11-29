// Package migrate runs numbered, idempotent CouchDB migrations and records
// which ones have been applied in the "migrations" database.
package migrate

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"north-west-publisher/data/couch"
)

// TrackingDB holds one document per applied migration. CouchDB reserves names
// starting with an underscore, so this one has none.
const TrackingDB = "migrations"

// Migration is a single step. ID sorts lexically, so use a zero-padded number
// prefix such as "0002_create_publications".
//
// Down undoes Up and is optional; `migrate down` refuses to revert a migration
// that has none. Like Up, it should be safe to run when partly applied.
type Migration struct {
	ID   string
	Up   func(ctx context.Context, c *couch.Client) error
	Down func(ctx context.Context, c *couch.Client) error
}

var registry []Migration

// Register adds a migration to the global list; call it from init().
func Register(m Migration) {
	registry = append(registry, m)
}

// Registered returns all registered migrations sorted by ID.
func Registered() []Migration {
	out := slices.Clone(registry)
	slices.SortFunc(out, func(a, b Migration) int { return strings.Compare(a.ID, b.ID) })
	return out
}

type appliedDoc struct {
	Rev       string `json:"_rev,omitempty"`
	AppliedAt string `json:"appliedAt"`
}

// Run applies every pending migration in order and stops at the first failure.
// It returns how many migrations were applied.
func Run(ctx context.Context, c *couch.Client, migrations []Migration, out io.Writer) (int, error) {
	if err := c.EnsureDB(ctx, TrackingDB); err != nil {
		return 0, err
	}
	applied := 0
	for _, m := range migrations {
		done, err := c.GetDoc(ctx, TrackingDB, m.ID, nil)
		if err != nil {
			return applied, err
		}
		if done {
			continue
		}
		fmt.Fprintf(out, "applying %s\n", m.ID)
		if err := m.Up(ctx, c); err != nil {
			return applied, fmt.Errorf("migration %s failed: %w", m.ID, err)
		}
		doc := appliedDoc{AppliedAt: time.Now().UTC().Format(time.RFC3339)}
		if err := c.PutDoc(ctx, TrackingDB, m.ID, doc); err != nil {
			return applied, fmt.Errorf("migration %s ran but could not be recorded: %w", m.ID, err)
		}
		applied++
	}
	if applied == 0 {
		fmt.Fprintln(out, "nothing to apply")
	}
	return applied, nil
}

// Rollback reverts up to steps applied migrations, newest first, and stops at
// the first failure or at a migration without a Down. migrations must be
// sorted by ID. It returns how many migrations were reverted.
func Rollback(ctx context.Context, c *couch.Client, migrations []Migration, steps int, out io.Writer) (int, error) {
	if steps < 1 {
		return 0, fmt.Errorf("steps must be at least 1")
	}
	if err := c.EnsureDB(ctx, TrackingDB); err != nil {
		return 0, err
	}
	reverted := 0
	for i := len(migrations) - 1; i >= 0 && reverted < steps; i-- {
		m := migrations[i]
		var doc appliedDoc
		done, err := c.GetDoc(ctx, TrackingDB, m.ID, &doc)
		if err != nil {
			return reverted, err
		}
		if !done {
			continue
		}
		if m.Down == nil {
			return reverted, fmt.Errorf("migration %s has no Down and cannot be reverted", m.ID)
		}
		fmt.Fprintf(out, "reverting %s\n", m.ID)
		if err := m.Down(ctx, c); err != nil {
			return reverted, fmt.Errorf("revert of %s failed: %w", m.ID, err)
		}
		if err := c.DeleteDoc(ctx, TrackingDB, m.ID, doc.Rev); err != nil {
			return reverted, fmt.Errorf("revert of %s ran but could not be unrecorded: %w", m.ID, err)
		}
		reverted++
	}
	if reverted == 0 {
		fmt.Fprintln(out, "nothing to revert")
	}
	return reverted, nil
}

// Status prints each migration as applied (with its timestamp) or pending.
func Status(ctx context.Context, c *couch.Client, migrations []Migration, out io.Writer) error {
	if err := c.EnsureDB(ctx, TrackingDB); err != nil {
		return err
	}
	for _, m := range migrations {
		var doc appliedDoc
		done, err := c.GetDoc(ctx, TrackingDB, m.ID, &doc)
		if err != nil {
			return err
		}
		if done {
			fmt.Fprintf(out, "applied  %s  (%s)\n", m.ID, doc.AppliedAt)
		} else {
			fmt.Fprintf(out, "pending  %s\n", m.ID)
		}
	}
	return nil
}
