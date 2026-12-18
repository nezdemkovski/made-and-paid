package contactmerges

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type MergeForm struct {
	OtherID int64 `json:"other_id"`
}

func (f *MergeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.OtherID, rule.Required))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MergeForm]()
	if err != nil {
		return web.Fail(err)
	}
	contact, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MergeContacts(r, models.CurrentAccountID(r), contact.ID, form.OtherID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "CONTACTS_MERGED")
	return web.RedirectRoute("contacts.show", &contact)
}
