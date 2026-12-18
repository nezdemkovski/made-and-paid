package contacts

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[actions.ContactListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.ContactsIn(models.CurrentAccountID(r), filters).Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}

func Show(r *web.Request) *web.Response {
	contact, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(contact)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ContactForm]()
	if err != nil {
		return web.Fail(err)
	}
	c, err := actions.StoreContact(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	changes, err := r.Validate[actions.ContactChanges]()
	if err != nil {
		return web.Fail(err)
	}
	contact, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	c, err := actions.ChangeContact(r, models.CurrentAccountID(r), contact.ID, changes)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(c)
}

func Destroy(r *web.Request) *web.Response {
	contact, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteContact(r, models.CurrentAccountID(r), contact.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
