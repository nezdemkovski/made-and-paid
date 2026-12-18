package cleanup

import (
	"context"
	"errors"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
)

type Delete struct {
	Path      string
	Directory bool
}

func (Delete) JobOptions() queue.Options {
	return queue.Options{
		Tries:   6,
		Backoff: []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, time.Hour, 6 * time.Hour},
	}
}

func (j Delete) Handle(ctx context.Context) error {
	remove := storage.Delete
	if j.Directory {
		remove = storage.DeleteDirectory
	}
	if err := remove(ctx, j.Path); err != nil {
		return err
	}
	if !j.Directory && localDisk(ctx) {
		if err := storage.DeleteDirectory(ctx, stagingDirectory(j.Path)); err != nil {
			return err
		}
	}
	_, err := db.Table("storage_deletions").WhereEq("path", j.Path).Delete(ctx)
	return err
}

func (j Delete) try(ctx context.Context) {
	err := j.Handle(ctx)
	if err == nil {
		return
	}
	retry, cancel := context.WithTimeout(context.WithoutCancel(db.Outside(ctx)), 10*time.Second)
	defer cancel()
	if _, dispatchErr := queue.Dispatch(retry, j); dispatchErr != nil {
		laravel.Report(retry, fmt.Errorf("queue cleanup of %s: %w", j.Path, errors.Join(err, dispatchErr)))
	}
}
