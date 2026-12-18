package actions

import (
	"context"
	"encoding/base64"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/mcpscope"
	"app/models"
	"app/support/apierr"
)

const mcpFileLimit = 2 << 20

var errMCPFileTooLarge = apierr.BadRequest("FILE_TOO_LARGE", "Files are limited to 2 MiB")

type MCPFileParent string

const (
	mcpFileInvoice  MCPFileParent = "invoice"
	mcpFileEstimate MCPFileParent = "estimate"
	mcpFileExpense  MCPFileParent = "expense"
)

type MCPFileDocument struct {
	DocumentType MCPFileParent `json:"document_type" jsonschema:"invoice or estimate. Attachments also support expense."`
	DocumentID   int64         `json:"document_id"`
}

type MCPAttachmentQuery struct {
	MCPFileDocument
	AttachmentID *int64 `json:"attachment_id,omitempty" jsonschema:"Omit to list attachment metadata."`
}

type MCPFile struct {
	Name     string `json:"name"`
	MimeType string `json:"mime_type"`
	Size     int    `json:"size"`
	Base64   string `json:"base64"`
}

type MCPAttachmentResult struct {
	Attachments []models.FileRef `json:"attachments"`
	File        *MCPFile         `json:"file,omitempty"`
}

func mcpFile(name, mimeType string, data []byte, err error) (MCPFile, error) {
	if errors.Is(err, storage.ErrTooLarge) || len(data) > mcpFileLimit {
		return MCPFile{}, errMCPFileTooLarge
	}
	if err != nil {
		return MCPFile{}, err
	}
	return MCPFile{Name: name, MimeType: mimeType, Size: len(data), Base64: base64.StdEncoding.EncodeToString(data)}, nil
}

func mcpFileParent[T any](ctx context.Context, accountID, id int64, section models.Section) (T, error) {
	scope := mcpscope.InvoicesRead
	if section == models.SectionExpenses {
		scope = mcpscope.ExpensesRead
	}
	if !mcpscope.Has(ctx, scope) || !models.Can(ctx, models.ViewSection(section)) {
		var zero T
		return zero, ErrFileNotFound
	}
	parent, err := model.Query[T]().Scope(models.InAccount[T](accountID)).Scope(models.Issued[T]).WhereEq("id", id).First(ctx)
	if db.IsNotFound(err) {
		return parent, ErrFileNotFound
	}
	return parent, err
}

func MCPDocumentPDF(ctx context.Context, accountID int64, in MCPFileDocument) (MCPFile, error) {
	return MCPPreview(ctx, func(ctx context.Context) (MCPFile, error) {
		switch in.DocumentType {
		case mcpFileInvoice:
			invoice, err := mcpFileParent[models.Invoice](ctx, accountID, in.DocumentID, models.SectionInvoices)
			if err != nil {
				return MCPFile{}, err
			}
			data, name, err := InvoicePDF(ctx, invoice)
			return mcpFile(name, "application/pdf", data, err)
		case mcpFileEstimate:
			estimate, err := mcpFileParent[models.Estimate](ctx, accountID, in.DocumentID, models.SectionInvoices)
			if err != nil {
				return MCPFile{}, err
			}
			data, name, err := EstimatePDF(ctx, estimate)
			return mcpFile(name, "application/pdf", data, err)
		default:
			return MCPFile{}, ErrFileNotFound
		}
	})
}

func (in MCPFileDocument) owner(ctx context.Context, accountID int64) (FileOwner, error) {
	switch in.DocumentType {
	case mcpFileInvoice:
		_, err := mcpFileParent[models.Invoice](ctx, accountID, in.DocumentID, models.SectionInvoices)
		return InvoiceFiles(in.DocumentID), err
	case mcpFileEstimate:
		_, err := mcpFileParent[models.Estimate](ctx, accountID, in.DocumentID, models.SectionInvoices)
		return EstimateFiles(in.DocumentID), err
	case mcpFileExpense:
		_, err := mcpFileParent[models.Expense](ctx, accountID, in.DocumentID, models.SectionExpenses)
		return ExpenseFiles(in.DocumentID), err
	default:
		return FileOwner{}, ErrFileNotFound
	}
}

func MCPDocumentAttachment(ctx context.Context, accountID int64, in MCPAttachmentQuery) (MCPAttachmentResult, error) {
	owner, err := in.owner(ctx, accountID)
	if err != nil {
		return MCPAttachmentResult{}, err
	}
	files, err := model.Query[models.File]().Scope(models.InAccount[models.File](accountID)).WhereEq(owner.column(), owner.id).Oldest().OrderBy("id").Limit(MaxAttachments).Get(ctx)
	if err != nil {
		return MCPAttachmentResult{}, err
	}
	result := MCPAttachmentResult{Attachments: make([]models.FileRef, 0, len(files))}
	for _, f := range files {
		result.Attachments = append(result.Attachments, f.Ref())
		if in.AttachmentID != nil && *in.AttachmentID == f.ID {
			data, err := storage.GetWithLimit(ctx, f.Path, mcpFileLimit)
			file, err := mcpFile(f.Name, f.MimeType, data, err)
			if err != nil {
				return MCPAttachmentResult{}, err
			}
			result.File = &file
		}
	}
	if in.AttachmentID != nil && result.File == nil {
		return MCPAttachmentResult{}, ErrFileNotFound
	}
	return result, nil
}
