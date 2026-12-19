package models

import (
	"strings"
	"time"

	"go.laravel.com/model"
)

type InboxFileStatus string

const (
	InboxFileNew        InboxFileStatus = "new"
	InboxFileInProgress InboxFileStatus = "in_progress"
)

type File struct {
	model.Model

	ID          int64            `json:"id"`
	AccountID   int64            `json:"-"`
	Name        string           `json:"name"`
	MimeType    string           `json:"mime_type"`
	Size        int64            `json:"size"`
	Path        string           `json:"-"`
	ExpenseID   *int64           `json:"expense_id"`
	InvoiceID   *int64           `json:"invoice_id"`
	EstimateID  *int64           `json:"estimate_id"`
	InboxStatus *InboxFileStatus `json:"inbox_status"`
	InboxNote   *string          `json:"inbox_note"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`

	Account *Account `json:"-" model:"belongs_to"`
}

type FileRef struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mime_type"`
	Size     int64  `json:"size"`
}

type InboxFile struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	MimeType   string          `json:"mime_type"`
	Size       int64           `json:"size"`
	Status     InboxFileStatus `json:"status"`
	Structured bool            `json:"structured"`
	Note       *string         `json:"note"`
	CreatedAt  time.Time       `json:"created_at"`
}

func (f File) MayBeStructured(suffix string) bool {
	name := strings.ToLower(f.Name)
	return suffix != "" && (strings.HasSuffix(name, strings.ToLower(suffix)) || strings.HasSuffix(name, ".xml"))
}

func (f File) Inbox(structuredSuffix string) InboxFile {
	status := InboxFileNew
	if f.InboxStatus != nil {
		status = *f.InboxStatus
	}
	return InboxFile{ID: f.ID, Name: f.Name, MimeType: f.MimeType, Size: f.Size, Status: status, Structured: f.MayBeStructured(structuredSuffix), Note: f.InboxNote, CreatedAt: f.CreatedAt}
}

type UploadedFile struct {
	FileRef
	Structured bool `json:"structured"`
}

func (f File) Uploaded(structuredSuffix string) UploadedFile {
	return UploadedFile{FileRef: f.Ref(), Structured: f.MayBeStructured(structuredSuffix)}
}

func (f File) Ref() FileRef {
	return FileRef{ID: f.ID, Name: f.Name, MimeType: f.MimeType, Size: f.Size}
}

func (f File) Section() (Section, bool) {
	switch {
	case f.InvoiceID != nil || f.EstimateID != nil:
		return SectionInvoices, true
	case f.ExpenseID != nil || f.InboxStatus != nil:
		return SectionExpenses, true
	}
	return "", false
}

func (f File) Attached() bool {
	return f.InvoiceID != nil || f.EstimateID != nil || f.ExpenseID != nil || f.InboxStatus != nil
}
