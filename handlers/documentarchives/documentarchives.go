package documentarchives

import (
	"io"
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	if r.URL.Query().Get("account_id") != strconv.FormatInt(accountID, 10) {
		return web.JSON(map[string]string{"code": "ACCOUNT_CHANGED"}).WithStatus(http.StatusConflict)
	}
	return web.StreamDownload("document-archive.zip", func(w io.Writer) error {
		return actions.WriteDocumentArchive(r, accountID, w)
	}).WithHeader("Cache-Control", "private, no-store")
}
