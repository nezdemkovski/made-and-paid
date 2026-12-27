package actions

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func saveExport(ctx context.Context, e models.Export, out exportFile, locked bool) (models.Export, error) {
	store := func(src io.Reader, size int64) (models.Export, error) {
		extension := strings.TrimPrefix(filepath.Ext(e.FileName), ".")
		err := withUpload(ctx, e.AccountID, extension, func(ctx context.Context, path string) error {
			file := models.File{Name: e.FileName, MimeType: e.Format.MimeType(), Size: size, Path: path}
			return publishExport(ctx, &e, out, locked, file, src)
		})
		return e, err
	}
	if out.write == nil {
		return store(bytes.NewReader(out.data), int64(len(out.data)))
	}

	tmp, err := os.CreateTemp("", "made-and-paid-export-*")
	if err != nil {
		return models.Export{}, fmt.Errorf("open temporary export: %w", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if err := out.write(tmp); err != nil {
		return models.Export{}, err
	}
	stat, err := tmp.Stat()
	if err != nil {
		return models.Export{}, fmt.Errorf("stat temporary export: %w", err)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return models.Export{}, fmt.Errorf("rewind temporary export: %w", err)
	}

	return store(tmp, stat.Size())
}

func ExportFileResponse(r *web.Request, e models.Export) *web.Response {
	if e.Status != models.ExportReady || e.FileID == nil {
		return web.Abort(http.StatusNotFound)
	}
	f, err := model.Find[models.File](r, *e.FileID)
	if err != nil {
		return web.Fail(err)
	}
	disk := storage.From(r)
	if e.Filters.V.InvoiceBundle {
		return web.DiskFile(disk, f.Path).
			WithHeader("Content-Type", f.MimeType).
			WithHeader("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": e.FileName}))
	}
	return web.DiskDownload(disk, f.Path, e.FileName).WithHeader("Content-Type", f.MimeType)
}
