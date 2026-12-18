package inboxarchives

import (
	"io"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	return web.StreamDownload("inbox.zip", func(w io.Writer) error {
		return actions.WriteInboxArchive(r, accountID, w)
	})
}
