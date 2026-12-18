package contactoverview

import (
	"context"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type OverviewQuery struct {
	Q string `json:"q,omitempty"`
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[OverviewQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	props := inertia.Props{
		"total": func(ctx context.Context) (int, error) {
			return actions.ContactCountOf(ctx, accountID)
		},
		"recent": func(ctx context.Context) ([]models.Contact, error) {
			return actions.RecentContactsOf(ctx, accountID)
		},
		"found": inertia.Optional(func(ctx context.Context) ([]models.Contact, error) {
			return actions.SearchContacts(ctx, accountID, strings.TrimSpace(q.Q))
		}),
	}
	if models.Can(r, models.ViewSection(models.SectionInvoices)) {
		props["uninvoiced"] = func(ctx context.Context) ([]actions.UninvoicedContact, error) {
			return actions.UninvoicedPreviewOf(ctx, accountID)
		}
	}
	if models.Can(r, models.ViewSection(models.SectionReports)) {
		year := models.Today(r).Year
		props["rankings"] = inertia.Defer(func(ctx context.Context) (actions.ContactRankings, error) {
			return actions.ContactRankingsOf(ctx, accountID, year)
		})
	}
	return inertia.Render("ContactOverview/Index", props)
}
