package cleanup

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
)

const recoveryDelay = 5 * time.Minute

func Schedule(ctx context.Context, jobs ...Delete) error {
	if len(jobs) == 0 {
		return nil
	}
	rows := make([]db.Values, len(jobs))
	for i, j := range jobs {
		rows[i] = j.pending(ctx)
	}
	if err := db.Table("storage_deletions").Insert(ctx, rows...); err != nil {
		return err
	}
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		for _, j := range jobs {
			j.try(ctx)
		}
		return nil
	})
}

func (j Delete) pending(ctx context.Context) db.Values {
	return db.Values{"path": j.Path, "directory": j.Directory, "retry_at": date.Now(ctx).Add(recoveryDelay)}
}

func ProtectUpload(ctx context.Context, path string, store func(context.Context) error) error {
	j := Delete{Path: path}
	if err := db.Table("storage_deletions").Insert(db.Outside(ctx), j.pending(ctx)); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		n, err := db.Table("storage_deletions").WhereEq("path", path).Delete(ctx)
		if err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("upload reservation expired for %s", path)
		}
		return store(ctx)
	})
}

type Sweep struct{}

func (Sweep) Handle(ctx context.Context) error {
	const batchSize = 100
	for range batchSize {
		var found bool
		err := db.Transaction(ctx, func(ctx context.Context) error {
			rows, err := db.Table("storage_deletions").Select("path", "directory").WhereLe("retry_at", date.Now(ctx)).
				OrderBy("retry_at").OrderBy("path").Limit(1).SkipLocked().Get[Delete](ctx)
			if err != nil || len(rows) == 0 {
				return err
			}
			found = true
			j := rows[0]
			if err := j.Handle(ctx); err != nil {
				laravel.Report(ctx, fmt.Errorf("recover storage deletion %s: %w", j.Path, err))
				_, err = db.Table("storage_deletions").WhereEq("path", j.Path).Update(ctx, db.Values{"retry_at": date.Now(ctx).Add(recoveryDelay)})
				return err
			}
			return nil
		})
		if err != nil || !found {
			return err
		}
	}
	return nil
}
