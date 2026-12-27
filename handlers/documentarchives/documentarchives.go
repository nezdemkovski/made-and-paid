package documentarchives

import (
	"io"
	"strconv"

	"go.laravel.com/web"

	"app/accountaccess"
	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	if r.URL.Query().Get("account_id") != strconv.FormatInt(accountID, 10) {
		return accountaccess.AccountChanged(r)
	}
	return web.StreamDownload("document-archive.zip", func(w io.Writer) error {
		return actions.WriteDocumentArchive(r, accountID, w)
	}).WithHeader("Cache-Control", "private, no-store")
}
