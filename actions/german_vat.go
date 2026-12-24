package actions

import (
	"context"

	"github.com/invopop/gobl/l10n"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/countries/de/vatreport"
)

func GermanTurnover(ctx context.Context, accountID int64, year int, startYear bool) (vatreport.Turnover, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return vatreport.Turnover{}, err
	}
	if company.Country != l10n.DE.String() || company.VatPayer() {
		return vatreport.Turnover{}, ErrCountryUnsupported
	}
	if year < 2025 || year > vatreport.Year {
		return vatreport.Turnover{}, errVatPeriodInvalid
	}
	r, err := germanVAT(ctx, accountID, vatreport.Period{Year: year, Month: 1, Months: 12, StartYear: startYear})
	return r.Turnover, err
}

func GermanVAT(ctx context.Context, accountID int64, year, month, months int, cash, startYear bool) (vatreport.Report, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return vatreport.Report{}, err
	}
	if company.Country != l10n.DE.String() {
		return vatreport.Report{}, ErrCountryUnsupported
	}
	p := vatreport.Period{Year: year, Month: month, Months: months, Cash: cash, StartYear: startYear, Payer: company.VatPayer()}
	if !p.Valid() {
		return vatreport.Report{}, errVatPeriodInvalid
	}
	return germanVAT(ctx, accountID, p)
}

func germanVAT(ctx context.Context, accountID int64, p vatreport.Period) (vatreport.Report, error) {
	p.AsOf = models.Today(ctx)
	from := date.Date{Year: p.Year - 1, Month: 1, Day: 1}
	to := from.AddYears(2)
	docs := vatreport.Documents{Payments: map[int64][]vatreport.Receipt{}}
	var err error
	docs.Invoices, err = db.Select[models.Invoice](ctx, `select i.* from invoices i where i.account_id=? and `+liveInvoice+` and i.status<>? and
 (i.issued_on>=? and i.issued_on<? or i.taxable_fulfillment_due>=? and i.taxable_fulfillment_due<? or exists
 (select from invoice_payments p where p.invoice_id=i.id and p.paid_on>=? and p.paid_on<?)) order by i.id`, accountID, models.InvoiceCancelled, from, to, from, to, from, to)
	if err != nil {
		return vatreport.Report{}, err
	}
	payments, err := db.Select[struct {
		InvoiceID int64
		PaidOn    date.Date
		Amount    numeric.Decimal
	}](ctx, `select p.invoice_id,p.paid_on,p.amount from invoice_payments p join invoices i on i.id=p.invoice_id
 where i.account_id=? and `+liveInvoice+` and i.status<>? and p.paid_on<? and p.tax_document_id is null
 and (i.issued_on>=? or i.taxable_fulfillment_due>=? or exists(select from invoice_payments r where r.invoice_id=i.id and r.paid_on>=?))
 order by p.paid_on,p.id`, accountID, models.InvoiceCancelled, to, from, from, from)
	if err != nil {
		return vatreport.Report{}, err
	}
	for _, r := range payments {
		docs.Payments[r.InvoiceID] = append(docs.Payments[r.InvoiceID], vatreport.Receipt{InvoiceID: r.InvoiceID, PaidOn: r.PaidOn, Amount: money.MustAmount(r.Amount)})
	}
	if p.Payer {
		docs.Expenses, err = db.Select[models.Expense](ctx, `select e.* from expenses e where e.account_id=? and `+liveExpense+`
 and (e.issued_on>=? and e.issued_on<? or e.taxable_fulfillment_due>=? and e.taxable_fulfillment_due<? or e.received_on>=? and e.received_on<?) order by e.id`, accountID, from, to, from, to, from, to)
		if err != nil {
			return vatreport.Report{}, err
		}
	}
	return vatreport.Calculate(p, docs), nil
}
