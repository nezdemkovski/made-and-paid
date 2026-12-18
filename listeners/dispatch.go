package listeners

import (
	"context"

	laravel "go.laravel.com"

	"app/support/dispatch"
)

func dispatchJob[E, J any](build func(E) J) laravel.Listener {
	return laravel.ListenAtDispatch(func(ctx context.Context, event E) error {
		job := build(event)
		if conditional, ok := any(job).(interface{ ShouldQueue() bool }); ok && !conditional.ShouldQueue() {
			return nil
		}
		return dispatch.Job(ctx, job)
	})
}
