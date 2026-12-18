package actions

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
)

type ProgressStatus string

const (
	ProgressOK       ProgressStatus = "ok"
	SchedulerStalled ProgressStatus = "scheduler_stalled"
	WorkerStalled    ProgressStatus = "worker_stalled"
	progressWindow                  = 3 * time.Minute
	schedulerKey                    = "progress:scheduler"
	workerKey                       = "progress:worker"
)

type BackgroundProgress struct {
	Status      ProgressStatus `json:"status"`
	SchedulerAt *time.Time     `json:"scheduler_at"`
	WorkerAt    *time.Time     `json:"worker_at"`
}

func RecordSchedulerProgress(ctx context.Context) error {
	return cache.Put(ctx, schedulerKey, date.Now(ctx), 24*time.Hour)
}

func RecordWorkerProgress(ctx context.Context) error {
	return cache.Put(ctx, workerKey, date.Now(ctx), 24*time.Hour)
}

func BackgroundProgressOf(ctx context.Context) (BackgroundProgress, error) {
	var p BackgroundProgress
	var err error
	p.SchedulerAt, _, err = cache.Get[*time.Time](ctx, schedulerKey)
	if err != nil {
		return p, err
	}
	p.WorkerAt, _, err = cache.Get[*time.Time](ctx, workerKey)
	if err != nil {
		return p, err
	}
	now := date.Now(ctx)
	switch {
	case p.SchedulerAt == nil || now.Sub(*p.SchedulerAt) >= progressWindow:
		p.Status = SchedulerStalled
	case p.WorkerAt == nil || now.Sub(*p.WorkerAt) >= progressWindow:
		p.Status = WorkerStalled
	default:
		p.Status = ProgressOK
	}
	return p, nil
}
