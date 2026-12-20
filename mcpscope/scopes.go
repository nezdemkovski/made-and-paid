package mcpscope

import (
	"context"
	"slices"
	"strings"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"

	"app/models"
)

type Scope string

const (
	CompanyRead    Scope = "company:read"
	InvoicesRead   Scope = "invoices:read"
	ContactsRead   Scope = "contacts:read"
	MailRead       Scope = "mail:read"
	InvoicesWrite  Scope = "invoices:write"
	InvoicesIssue  Scope = "invoices:issue"
	PaymentsWrite  Scope = "payments:write"
	MailSend       Scope = "mail:send"
	TemplatesWrite Scope = "templates:write"
	SchedulesWrite Scope = "schedules:write"
	FilesRead      Scope = "files:read"
	ExpensesRead   Scope = "expenses:read"
	ExpensesWrite  Scope = "expenses:write"
	InboxRead      Scope = "inbox:read"
	InboxWrite     Scope = "inbox:write"
	BankingRead    Scope = "banking:read"
	InventoryRead  Scope = "inventory:read"
	InventoryWrite Scope = "inventory:write"
	ContactsWrite  Scope = "contacts:write"
	DealsRead      Scope = "deals:read"
	DealsWrite     Scope = "deals:write"
	ActivityRead   Scope = "activity:read"
	TasksWrite     Scope = "tasks:write"
	SettingsRead   Scope = "settings:read"
	ReportsRead    Scope = "reports:read"
	TaxesRead      Scope = "taxes:read"
	ExportsRead    Scope = "exports:read"
)

type Tool string

const (
	ListCompanies                Tool = "list_companies"
	GetCompanyContext            Tool = "get_company_context"
	ListInvoices                 Tool = "list_invoices"
	GetInvoice                   Tool = "get_invoice"
	FindContacts                 Tool = "find_contacts"
	ListEstimates                Tool = "list_estimates"
	GetEstimate                  Tool = "get_estimate"
	ListInvoiceTemplates         Tool = "list_invoice_templates"
	GetInvoiceTemplate           Tool = "get_invoice_template"
	ListDocumentDrafts           Tool = "list_document_drafts"
	ListScheduledEmails          Tool = "list_scheduled_emails"
	PreviewInvoice               Tool = "preview_invoice"
	PreviewEstimate              Tool = "preview_estimate"
	SaveInvoiceDraft             Tool = "save_invoice_draft"
	SaveEstimateDraft            Tool = "save_estimate_draft"
	IssueInvoice                 Tool = "issue_invoice"
	IssueEstimate                Tool = "issue_estimate"
	RecordInvoicePayment         Tool = "record_invoice_payment"
	IssuePaymentTaxDocument      Tool = "issue_payment_tax_document"
	SendDocumentEmail            Tool = "send_document_email"
	MarkDocumentSent             Tool = "mark_document_sent"
	SetEstimateOutcome           Tool = "set_estimate_outcome"
	SaveInvoiceTemplate          Tool = "save_invoice_template"
	SetRecurringInvoiceSchedule  Tool = "set_recurring_invoice_schedule"
	GetDocumentPDF               Tool = "get_document_pdf"
	GetDocumentAttachment        Tool = "get_document_attachment"
	ListExpenses                 Tool = "list_expenses"
	GetExpense                   Tool = "get_expense"
	PreviewExpense               Tool = "preview_expense"
	CreateExpense                Tool = "create_expense"
	UpdateExpense                Tool = "update_expense"
	RecordExpensePayment         Tool = "record_expense_payment"
	ListRecurringExpenses        Tool = "list_recurring_expenses"
	GetRecurringExpense          Tool = "get_recurring_expense"
	SaveRecurringExpense         Tool = "save_recurring_expense"
	SetRecurringExpenseSchedule  Tool = "set_recurring_expense_schedule"
	ListInboxFiles               Tool = "list_inbox_files"
	UpdateInboxNote              Tool = "update_inbox_note"
	AttachInboxFileToExpense     Tool = "attach_inbox_file_to_expense"
	ListLedgerAccounts           Tool = "list_ledger_accounts"
	GetLedgerAccount             Tool = "get_ledger_account"
	ListBankMovements            Tool = "list_bank_movements"
	GetBankMovement              Tool = "get_bank_movement"
	ListInventoryItems           Tool = "list_inventory_items"
	GetInventoryItem             Tool = "get_inventory_item"
	ListInventoryMoves           Tool = "list_inventory_moves"
	GetInventoryMove             Tool = "get_inventory_move"
	CreateInventoryItem          Tool = "create_inventory_item"
	UpdateInventoryItem          Tool = "update_inventory_item"
	RecordInventoryMove          Tool = "record_inventory_move"
	GetContact                   Tool = "get_contact"
	CreateContact                Tool = "create_contact"
	UpdateContact                Tool = "update_contact"
	ListLatelyUninvoicedContacts Tool = "list_lately_uninvoiced_contacts"
	ListDeals                    Tool = "list_deals"
	GetDeal                      Tool = "get_deal"
	CreateDeal                   Tool = "create_deal"
	MoveDeal                     Tool = "move_deal"
	AddDealNextStep              Tool = "add_deal_next_step"
	CompleteDealNextStep         Tool = "complete_deal_next_step"
	ListEvents                   Tool = "list_events"
	ListTasks                    Tool = "list_tasks"
	ResolveTask                  Tool = "resolve_task"
	ReopenTask                   Tool = "reopen_task"
	ListPaymentAccounts          Tool = "list_payment_accounts"
	ListNumberSeries             Tool = "list_number_series"
	ListTags                     Tool = "list_tags"
	ListExchangeRates            Tool = "list_exchange_rates"
	GetFinancialSummary          Tool = "get_financial_summary"
	GetReportRankings            Tool = "get_report_rankings"
	GetGoalProgress              Tool = "get_goal_progress"
	GetTagBreakdown              Tool = "get_tag_breakdown"
	GetVatThreshold              Tool = "get_vat_threshold"
	GetVatSummary                Tool = "get_vat_summary"
	GetIncomeTaxEstimate         Tool = "get_income_tax_estimate"
	ListExports                  Tool = "list_exports"
)

var required = map[Tool]Scope{
	GetCompanyContext:            CompanyRead,
	ListInvoices:                 InvoicesRead,
	GetInvoice:                   InvoicesRead,
	FindContacts:                 ContactsRead,
	ListEstimates:                InvoicesRead,
	GetEstimate:                  InvoicesRead,
	ListInvoiceTemplates:         InvoicesRead,
	GetInvoiceTemplate:           InvoicesRead,
	ListDocumentDrafts:           InvoicesRead,
	ListScheduledEmails:          MailRead,
	PreviewInvoice:               InvoicesRead,
	PreviewEstimate:              InvoicesRead,
	SaveInvoiceDraft:             InvoicesWrite,
	SaveEstimateDraft:            InvoicesWrite,
	IssueInvoice:                 InvoicesIssue,
	IssueEstimate:                InvoicesIssue,
	RecordInvoicePayment:         PaymentsWrite,
	IssuePaymentTaxDocument:      InvoicesIssue,
	SendDocumentEmail:            MailSend,
	MarkDocumentSent:             InvoicesWrite,
	SetEstimateOutcome:           InvoicesWrite,
	SaveInvoiceTemplate:          TemplatesWrite,
	SetRecurringInvoiceSchedule:  SchedulesWrite,
	GetDocumentPDF:               FilesRead,
	GetDocumentAttachment:        FilesRead,
	ListExpenses:                 ExpensesRead,
	GetExpense:                   ExpensesRead,
	PreviewExpense:               ExpensesRead,
	CreateExpense:                ExpensesWrite,
	UpdateExpense:                ExpensesWrite,
	RecordExpensePayment:         PaymentsWrite,
	ListRecurringExpenses:        ExpensesRead,
	GetRecurringExpense:          ExpensesRead,
	SaveRecurringExpense:         SchedulesWrite,
	SetRecurringExpenseSchedule:  SchedulesWrite,
	ListInboxFiles:               InboxRead,
	UpdateInboxNote:              InboxWrite,
	AttachInboxFileToExpense:     InboxWrite,
	ListLedgerAccounts:           BankingRead,
	GetLedgerAccount:             BankingRead,
	ListBankMovements:            BankingRead,
	GetBankMovement:              BankingRead,
	ListInventoryItems:           InventoryRead,
	GetInventoryItem:             InventoryRead,
	ListInventoryMoves:           InventoryRead,
	GetInventoryMove:             InventoryRead,
	CreateInventoryItem:          InventoryWrite,
	UpdateInventoryItem:          InventoryWrite,
	RecordInventoryMove:          InventoryWrite,
	GetContact:                   ContactsRead,
	CreateContact:                ContactsWrite,
	UpdateContact:                ContactsWrite,
	ListLatelyUninvoicedContacts: ContactsRead,
	ListDeals:                    DealsRead,
	GetDeal:                      DealsRead,
	CreateDeal:                   DealsWrite,
	MoveDeal:                     DealsWrite,
	AddDealNextStep:              DealsWrite,
	CompleteDealNextStep:         DealsWrite,
	ListEvents:                   ActivityRead,
	ListTasks:                    ActivityRead,
	ResolveTask:                  TasksWrite,
	ReopenTask:                   TasksWrite,
	ListPaymentAccounts:          SettingsRead,
	ListNumberSeries:             SettingsRead,
	ListTags:                     SettingsRead,
	ListExchangeRates:            SettingsRead,
	GetFinancialSummary:          ReportsRead,
	GetReportRankings:            ReportsRead,
	GetGoalProgress:              ReportsRead,
	GetTagBreakdown:              ReportsRead,
	GetVatThreshold:              TaxesRead,
	GetVatSummary:                TaxesRead,
	GetIncomeTaxEstimate:         TaxesRead,
	ListExports:                  ExportsRead,
}

func All() []string {
	scopes := make([]string, 0, len(required))
	for _, scope := range required {
		scopes = append(scopes, string(scope))
	}
	slices.Sort(scopes)
	return slices.Compact(scopes)
}

func ConsentedScopes(scopes []string, direct bool) []string {
	if direct {
		return scopes
	}
	return slices.DeleteFunc(scopes, func(s string) bool { return Scope(s).directWrite() })
}

func (s Scope) directWrite() bool {
	return strings.HasSuffix(string(s), ":write") || s == InvoicesIssue
}

func Writes(scopes []string) bool {
	for _, s := range scopes {
		if scope := Scope(s); scope.directWrite() || scope == MailSend {
			return true
		}
	}
	return false
}

func Has(ctx context.Context, scope Scope) bool {
	if info := mcpauth.TokenInfoFromContext(ctx); info != nil {
		scopes, restricted := ctx.Value(scopesKey{}).([]string)
		return slices.Contains(info.Scopes, string(scope)) && (!restricted || slices.Contains(scopes, string(scope)))
	}
	return false
}

func Required(tool Tool) Scope { return required[tool] }

func Known(tool string) bool { _, ok := required[Tool(tool)]; return ok }

func Allowed(ctx context.Context, name string) bool {
	tool := Tool(name)
	scope, ok := required[tool]
	if !ok || !Has(ctx, scope) {
		return false
	}
	switch tool {
	case GetDocumentPDF, ListLatelyUninvoicedContacts:
		return Has(ctx, InvoicesRead)
	case GetDocumentAttachment:
		return Has(ctx, InvoicesRead) && models.Can(ctx, models.ViewSection(models.SectionInvoices)) || Has(ctx, ExpensesRead) && models.Can(ctx, models.ViewSection(models.SectionExpenses))
	case AttachInboxFileToExpense:
		return Has(ctx, ExpensesWrite)
	}
	return true
}
