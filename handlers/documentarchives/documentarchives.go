package documentarchives

import (
	"io"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	return web.StreamDownload("document-archive.zip", func(w io.Writer) error {
		return actions.WriteDocumentArchive(r, accountID, w)
	}).WithHeader("Cache-Control", "private, no-store")
}
