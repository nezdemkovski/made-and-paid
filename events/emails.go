package events

type InvoicePaid struct {
	PaymentID           int64
	AccountID           int64
	InvoiceID           int64
	Paid                bool
	FinalInvoiceID      *int64
	TaxDocumentID       *int64
	ThankYou            *bool
	InvoiceFromProforma *bool
	TaxDocument         *bool
}

type RecurringInvoiceIssued struct {
	AccountID int64
	InvoiceID int64
}
