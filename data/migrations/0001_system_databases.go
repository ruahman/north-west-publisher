// Package migrations holds the numbered CouchDB migrations. Each file
// registers itself in init(); add new ones with the next number.
package migrations

import (
	"context"

	"north-west-publisher/data/couch"
	"north-west-publisher/data/migrate"
)

func init() {
	migrate.Register(migrate.Migration{
		ID: "0001_system_databases",
		Up: func(ctx context.Context, c *couch.Client) error {
			// CouchDB logs errors on startup until these exist.
			for _, db := range []string{"_users", "_replicator"} {
				if err := c.EnsureDB(ctx, db); err != nil {
					return err
				}
			}
			return nil
		},
		Down: func(ctx context.Context, c *couch.Client) error {
			// Destructive: drops all users and replication documents.
			for _, db := range []string{"_replicator", "_users"} {
				if err := c.DeleteDB(ctx, db); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
