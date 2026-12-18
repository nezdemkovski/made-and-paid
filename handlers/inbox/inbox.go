package inbox

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type InboxQuery struct {
	Q string `json:"q,omitempty"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[InboxQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	o, err := actions.InboxOverviewOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Inbox/Show", inertia.Props{
		"files": o.Files, "drafts": o.Drafts, "limits": o.Limits,
		"candidates": inertia.Optional(func(ctx context.Context) ([]models.ExpenseView, error) {
			return actions.InboxCandidates(ctx, accountID, q.Q)
		}),
	})
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.EmptyInbox(r, models.CurrentAccountID(r)); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "INBOX_EMPTIED")
	return web.RedirectRoute("inbox.show")
}
