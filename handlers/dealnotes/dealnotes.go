package dealnotes

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealNoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.StoreDealNote(r, models.CurrentAccountID(r), deal.ID, form); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DealNoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	note, err := actions.ChildFromRoute[models.DealNote](r, "deal_id", deal.ID, "note")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateDealNote(r, models.CurrentAccountID(r), deal.ID, note.ID, form); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}

func Destroy(r *web.Request) *web.Response {
	deal, err := actions.FromRoute[models.Deal](r)
	if err != nil {
		return web.Fail(err)
	}
	note, err := actions.ChildFromRoute[models.DealNote](r, "deal_id", deal.ID, "note")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteDealNote(r, models.CurrentAccountID(r), deal.ID, note.ID); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("deals.show", &deal)
}
