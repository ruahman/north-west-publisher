// Command migrate applies or reports CouchDB migrations.
//
//	migrate up         apply pending migrations
//	migrate down [N]   revert the newest N applied migrations (default 1)
//	migrate status     show applied and pending migrations
//
// Connection settings come from COUCHDB_URL, COUCHDB_USER and COUCHDB_PASSWORD.
package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"north-west-publisher/data/couch"
	"north-west-publisher/data/migrate"
	_ "north-west-publisher/data/migrations"
)

func main() {
	const usage = "usage: migrate up | migrate down [N] | migrate status"
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	steps := 1
	switch os.Args[1] {
	case "up", "status":
		if len(os.Args) != 2 {
			fmt.Fprintln(os.Stderr, usage)
			os.Exit(2)
		}
	case "down":
		if len(os.Args) == 3 {
			n, err := strconv.Atoi(os.Args[2])
			if err != nil || n < 1 {
				fmt.Fprintln(os.Stderr, "N must be a whole number of at least 1")
				os.Exit(2)
			}
			steps = n
		}
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	ctx := context.Background()
	c := couch.FromEnv()
	if err := c.WaitReady(ctx, 30*time.Second); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "up":
		_, err = migrate.Run(ctx, c, migrate.Registered(), os.Stdout)
	case "down":
		_, err = migrate.Rollback(ctx, c, migrate.Registered(), steps, os.Stdout)
	case "status":
		err = migrate.Status(ctx, c, migrate.Registered(), os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
