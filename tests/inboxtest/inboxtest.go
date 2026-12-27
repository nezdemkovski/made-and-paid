package inboxtest

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"os"

	"go.laravel.com/web"

	"app/actions"
)

func Store(ctx context.Context, accountID int64, name string, content []byte) (int64, error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", name)
	if err != nil {
		return 0, err
	}
	if _, err := part.Write(content); err != nil {
		return 0, err
	}
	if err := form.Close(); err != nil {
		return 0, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "/", &body)
	if err != nil {
		return 0, err
	}
	request.Header.Set("Content-Type", form.FormDataContentType())
	bound, err := web.NewRequest(request).Bind[actions.InboxUploadForm]()
	if err != nil {
		return 0, err
	}
	defer os.Remove(bound.File.Path())
	return actions.StoreInboxFile(ctx, accountID, bound.File)
}
