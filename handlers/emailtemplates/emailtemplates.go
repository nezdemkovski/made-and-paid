package emailtemplates

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/apierr"
	"app/support/emails"
	"app/support/toast"
)

var errUnknownKind = apierr.NotFound("EMAIL_TEMPLATE_NOT_FOUND", "There is no such email")

type TemplateQuery struct {
	Language models.Language `json:"language,omitempty"`
}

func Edit(r *web.Request) *web.Response {
	kind, language, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	t, err := actions.EmailTemplateOf(r, accountID, kind, language)
	if err != nil {
		return web.Fail(err)
	}
	templates, err := actions.EmailTemplatesOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("EmailTemplates/Edit", inertia.Props{
		"templates": templates,
		"template":  t, "languages": models.Languages, "placeholders": emails.PlaceholdersFor(kind),
	})
}

func Update(r *web.Request) *web.Response {
	kind, ok := kindOf(r)
	if !ok {
		return web.Fail(errUnknownKind)
	}
	form, err := r.Validate[actions.EmailTemplateForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveEmailTemplate(r, models.CurrentAccountID(r), kind, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EMAIL_TEMPLATE_SAVED")
	return redirectTo(kind, form.Language)
}

func Destroy(r *web.Request) *web.Response {
	kind, language, err := target(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ResetEmailTemplate(r, models.CurrentAccountID(r), kind, language); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EMAIL_TEMPLATE_RESET")
	return redirectTo(kind, language)
}

func target(r *web.Request) (models.EmailKind, models.Language, error) {
	kind, ok := kindOf(r)
	if !ok {
		return "", "", errUnknownKind
	}
	q, err := r.Query[TemplateQuery]()
	if err != nil {
		return "", "", err
	}
	language, err := actions.EmailTemplateLanguage(r, models.CurrentAccountID(r), q.Language)
	return kind, language, err
}

func kindOf(r *web.Request) (models.EmailKind, bool) {
	kind := models.EmailKind(r.PathValue("kind"))
	return kind, slices.Contains(models.EmailKinds, kind)
}

func redirectTo(kind models.EmailKind, language models.Language) *web.Response {
	return web.RedirectRoute("email-templates.edit", "kind", string(kind), "language", string(language))
}
