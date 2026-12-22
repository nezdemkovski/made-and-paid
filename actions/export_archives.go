package actions

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"go.laravel.com/lang"
	"io"
	"path"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/support/documents"
)

func writeInvoiceArchive(ctx context.Context, dst io.Writer, rows []models.Invoice, format models.ExportFormat) error {
	document, _ := documents.Registry().ArchivedFormat(string(format))
	archive := zip.NewWriter(dst)
	names := archiveNames{}
	for _, invoice := range rows {
		name := SafeFileName(numberOr(invoice.Number, invoice.ID))
		var data []byte
		var err error
		switch format {
		case models.ExportZip:
			data, _, err = InvoicePDF(ctx, invoice)
			name += ".pdf"
		default:
			var exported ExportedDocument
			exported, err = InvoiceExport(ctx, invoice, document.Key)
			data, name = exported.Data, document.FileName(name)
		}
		if err != nil {
			return err
		}
		if err := writeArchiveEntry(archive, names.unique(name), bytes.NewReader(data)); err != nil {
			return err
		}
	}
	return archive.Close()
}

func writeExpenseISDOC(ctx context.Context, dst io.Writer, rows []models.Expense) error {
	archive := zip.NewWriter(dst)
	names := archiveNames{}
	for _, expense := range rows {
		data, name, err := ExpenseIsdoc(ctx, expense)
		if err != nil {
			return err
		}
		name = SafeFileName(strings.TrimSuffix(name, ".isdoc")) + ".isdoc"
		if err := writeArchiveEntry(archive, names.unique(name), bytes.NewReader(data)); err != nil {
			return err
		}
	}
	return archive.Close()
}

func writeArchiveEntry(archive *zip.Writer, name string, src io.Reader) error {
	dst, err := archive.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	return err
}

func expenseAttachments(ids []int64) *model.Builder[models.File] {
	return model.Query[models.File]().WhereIn("expense_id", ids).OrderBy("id")
}

func writeExpenseAttachments(ctx context.Context, dst io.Writer, rows []models.Expense, attached []models.File) error {
	numbers := map[int64]string{}
	folder := lang.Get(ctx, "exports.expenses.folder")
	for _, r := range rows {
		numbers[r.ID] = folder
		if r.Number != nil && *r.Number != "" {
			numbers[r.ID] = *r.Number
		}
	}
	archive := zip.NewWriter(dst)
	names := archiveNames{}
	for _, a := range attached {
		name := names.unique(SafeFileName(numbers[*a.ExpenseID]) + "/" + SafeFileName(a.Name))
		if err := copyExportAttachment(ctx, archive, a, name); err != nil {
			return err
		}
	}
	return archive.Close()
}

func copyExportAttachment(ctx context.Context, archive *zip.Writer, file models.File, name string) error {
	src, err := storage.ReadStream(ctx, file.Path)
	if err != nil {
		return fmt.Errorf("read file %d: %w", file.ID, err)
	}
	defer src.Close()
	return writeArchiveEntry(archive, name, src)
}

type archiveNames map[string]bool

func (names archiveNames) unique(name string) string {
	if names[strings.ToLower(name)] {
		ext := path.Ext(name)
		base := strings.TrimSuffix(name, ext)
		for n := 2; names[strings.ToLower(name)]; n++ {
			name = fmt.Sprintf("%s-%d%s", base, n, ext)
		}
	}
	names[strings.ToLower(name)] = true
	return name
}
