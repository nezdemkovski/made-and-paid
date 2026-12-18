package dispatch

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/queue"
)

func UsesDatabase(ctx context.Context) bool {
	cfg := config.From(ctx).Queue
	conn := cfg.Connections[cfg.Default]
	return conn.Driver == "database" && conn.Connection == ""
}

func Job(ctx context.Context, job any) error {
	if !UsesDatabase(ctx) || !db.InTransaction(ctx) {
		_, err := queue.Dispatch(ctx, job)
		return err
	}

	cfg := config.From(ctx).Queue
	conn := cfg.Connections[cfg.Default]
	tx := db.From(ctx)
	q, err := queue.New(queue.Config{
		Default: cfg.Default,
		Connections: map[string]queue.Connection{
			cfg.Default: {Driver: queue.NewDatabaseDriver(tx, conn.Table), Queue: conn.Queue},
		},
		Jobs: []any{job},
	})
	if err != nil {
		return err
	}
	_, err = q.Dispatch(tx.AsCommitted().Context(ctx), job)
	return err
}
