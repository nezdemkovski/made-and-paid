package actions

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"app/models"
	"app/services"
)

func writeMergedInvoices(ctx context.Context, dst io.Writer, rows []models.Invoice) error {
	if len(rows) == 1 {
		pdf, _, err := InvoicePDF(ctx, rows[0])
		if err != nil {
			return err
		}
		_, err = dst.Write(pdf)
		return err
	}

	dir, err := os.MkdirTemp("", "made-and-paid-export-pdfs-*")
	if err != nil {
		return fmt.Errorf("open temporary PDF directory: %w", err)
	}
	defer os.RemoveAll(dir)

	paths := make([]string, 0, len(rows))
	for i, invoice := range rows {
		pdf, _, err := InvoicePDF(ctx, invoice)
		if err != nil {
			return err
		}
		path := filepath.Join(dir, fmt.Sprintf("%05d.pdf", i))
		if err := os.WriteFile(path, pdf, 0600); err != nil {
			return fmt.Errorf("write temporary invoice PDF: %w", err)
		}
		paths = append(paths, path)
	}
	return services.From(ctx).Pdf.MergeFiles(ctx, paths, dst)
}
