package contactvcards

import (
	"fmt"
	"strings"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	c, err := actions.FromRoute[models.Contact](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(fmt.Sprintf("kontakt-%d.vcf", c.ID), strings.NewReader(actions.ContactVCard(c))).
		WithHeader("Content-Type", "text/vcard; charset=utf-8")
}
