package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type ExportKind string

const (
	ExportInvoices  ExportKind = "invoices"
	ExportExpenses  ExportKind = "expenses"
	ExportRecurring ExportKind = "recurring"
)

var ExportKinds = []ExportKind{ExportInvoices, ExportExpenses, ExportRecurring}

type ExportFormat string

const (
	ExportPdf      ExportFormat = "pdf"
	ExportZip      ExportFormat = "zip"
	ExportXlsx     ExportFormat = "xlsx"
	ExportCsv      ExportFormat = "csv"
	ExportIsdocZip ExportFormat = "isdoc.zip"
	ExportUblZip   ExportFormat = "ubl.zip"
	ExportXml      ExportFormat = "xml"
)

var ExportFormats = []ExportFormat{ExportPdf, ExportZip, ExportXlsx, ExportCsv, ExportIsdocZip, ExportUblZip, ExportXml}

var ExportFormatsOf = map[ExportKind][]ExportFormat{
	ExportInvoices:  {ExportPdf, ExportZip, ExportXlsx, ExportCsv, ExportIsdocZip, ExportUblZip, ExportXml},
	ExportExpenses:  {ExportZip, ExportIsdocZip, ExportXlsx, ExportCsv, ExportXml},
	ExportRecurring: {ExportXlsx, ExportCsv},
}

var ExportMimeTypes = map[ExportFormat]string{
	ExportPdf:      "application/pdf",
	ExportZip:      "application/zip",
	ExportIsdocZip: "application/zip",
	ExportUblZip:   "application/zip",
	ExportXlsx:     "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	ExportCsv:      "text/csv; charset=utf-8",
	ExportXml:      "application/xml",
}

type DateColumn string

const (
	DateIssued   DateColumn = "issued"
	DateTaxable  DateColumn = "taxable"
	DatePaid     DateColumn = "paid"
	DateReceived DateColumn = "received"
	DateExpires  DateColumn = "expires"
)

var ExportDateColumns = []DateColumn{DateIssued, DatePaid, DateTaxable}

var ExportInvoiceStatuses = []DisplayStatus{DisplayOpen, DisplaySent, DisplayOverdue, DisplayPaid, DisplayCancelled, DisplayUncollectible}

var ExpenseDisplayStatuses = []ExpenseDisplayStatus{ExpenseDisplayOpen, ExpenseDisplayOverdue, ExpenseDisplayPaid}

type ExportFilters struct {
	Period        string       `json:"period,omitempty"`
	Year          *int         `json:"year,omitempty"`
	DateFrom      *date.Date   `json:"date_from,omitempty"`
	DateTo        *date.Date   `json:"date_to,omitempty"`
	DateColumn    DateColumn   `json:"date_column,omitempty"`
	ContactID     int64        `json:"contact_id,omitempty"`
	Statuses      []string     `json:"statuses,omitempty"`
	DocumentType  DocumentType `json:"document_type,omitempty"`
	IDs           []int64      `json:"ids,omitempty"`
	LockExported  bool         `json:"lock_exported,omitempty"`
	InvoiceBundle bool         `json:"invoice_bundle,omitempty"`
}

type ExportStatus string

const (
	ExportPending ExportStatus = "pending"
	ExportReady   ExportStatus = "ready"
	ExportFailed  ExportStatus = "failed"
)

type Export struct {
	model.Model

	ID           int64                  `json:"id"`
	AccountID    int64                  `json:"-"`
	Kind         ExportKind             `json:"kind"`
	Status       ExportStatus           `json:"status"`
	Format       ExportFormat           `json:"format"`
	Filters      db.JSON[ExportFilters] `json:"filters"`
	Count        int                    `json:"count"`
	OmittedCount int                    `json:"omitted_count" db:",default"`
	FileID       *int64                 `json:"-"`
	FileName     string                 `json:"file_name"`
	Size         int64                  `json:"size"`
	Locked       bool                   `json:"locked"`
	CreatedByID  *int64                 `json:"-"`
	CreatedAt    time.Time              `json:"created_at"`
}

type ExportView struct {
	Export
	Author *string `json:"author" db:"author"`
}

func (e Export) Section() Section {
	if e.Filters.V.InvoiceBundle {
		return SectionInvoices
	}
	return SectionReports
}
