package cleanup

import (
	"context"
	"errors"
	"fmt"
	"path"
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
	return j.finish(ctx)
}

func (j Delete) finish(ctx context.Context) error {
	if !j.Directory && localDisk(ctx) {
		if err := storage.DeleteDirectory(ctx, stagingDirectory(j.Path)); err != nil {
			return err
		}
	}
	_, err := db.Table("storage_deletions").WhereEq("path", j.Path).Delete(ctx)
	return err
}

func tryDeletes(ctx context.Context, jobs []Delete) {
	failures, batched := deleteBatch(ctx, jobs)
	for _, j := range jobs {
		if !batched {
			j.try(ctx)
			continue
		}
		err := failures[j.Path]
		if err == nil {
			err = j.finish(ctx)
		}
		if err != nil {
			j.retry(ctx, err)
		}
	}
}

func deleteBatch(ctx context.Context, jobs []Delete) (map[string]error, bool) {
	if len(jobs) < 2 {
		return nil, false
	}
	paths := make([]string, len(jobs))
	for i, j := range jobs {
		if j.Directory || path.Clean(j.Path) != j.Path {
			return nil, false
		}
		paths[i] = j.Path
	}
	err := storage.DeleteMany(ctx, paths)
	if err == nil {
		return nil, true
	}
	failed, ok := errors.AsType[*storage.DeleteError](err)
	if !ok {
		return nil, false
	}
	failures := make(map[string]error, len(failed.Failures))
	for _, failure := range failed.Failures {
		failures[failure.Path] = failure.Err
	}
	return failures, true
}

func (j Delete) try(ctx context.Context) {
	if err := j.Handle(ctx); err != nil {
		j.retry(ctx, err)
	}
}

func (j Delete) retry(ctx context.Context, err error) {
	retry, cancel := context.WithTimeout(context.WithoutCancel(db.Outside(ctx)), 10*time.Second)
	defer cancel()
	if _, dispatchErr := queue.Dispatch(retry, j); dispatchErr != nil {
		laravel.Report(retry, fmt.Errorf("queue cleanup of %s: %w", j.Path, errors.Join(err, dispatchErr)))
	}
}
