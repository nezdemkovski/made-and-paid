package contactimports

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/apierr"
	"app/support/toast"
)

var errImportInvalid = apierr.BadRequest("IMPORT_INVALID", "The file has errors; nothing was imported")

func Create(r *web.Request) *web.Response {
	return inertia.Render("ContactImports/Create", inertia.Props{"columns": actions.ContactCsvColumns, "separators": actions.CsvSeparators})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ImportForm]()
	if err != nil {
		return web.Fail(err)
	}
	result, err := actions.ImportContacts(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	if len(result.Errors) > 0 {
		errImportInvalid.Flash(r)
		inertia.Flash(r, "importErrors", result.Errors)
		return web.Back()
	}
	toast.FlashWith(r, "CONTACTS_IMPORTED", map[string]any{"count": result.Created})
	return web.RedirectRoute("contacts.index")
}
