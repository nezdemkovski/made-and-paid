package emailsettings

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	s, err := actions.EmailSettingsViewOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	templates, err := actions.EmailTemplatesOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("EmailSettings/Show", inertia.Props{"settings": s, "templates": templates})
}

func Edit(r *web.Request) *web.Response {
	s, err := actions.EmailSettingsViewOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("EmailSettings/Edit", inertia.Props{
		"settings":           s,
		"pdfAttachmentModes": models.PdfAttachmentModes,
		"automationModes":    models.AutomationModes,
		"emailTriggers":      models.EmailTriggers,
		"sendingTimes":       sendingTimes(),
		"linksWork":          actions.LinksWork(r),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.EmailSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateEmailSettings(r, models.CurrentAccountID(r), form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EMAIL_SETTINGS_SAVED")
	return web.RedirectRoute("email-settings.show")
}

func sendingTimes() []string {
	times := make([]string, 0, 48)
	for h := range 24 {
		times = append(times, fmt.Sprintf("%02d:00", h), fmt.Sprintf("%02d:30", h))
	}
	return times
}
