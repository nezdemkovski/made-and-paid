package documentlists

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/support/apierr"
)

type contactQuery struct {
	Term string `json:"contact_query,omitempty"`
}

func ContactMatches(r *web.Request, find func(context.Context, string) (actions.ContactMatches, error)) *inertia.Prop {
	return inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.ContactMatches, error) {
		q, err := r.Query[contactQuery]()
		if err != nil {
			return actions.ContactMatches{}, err
		}
		return find(ctx, q.Term)
	}))
}
