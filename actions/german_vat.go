package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/num"
	"go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/countries/de"
	"app/support/tax/countries/de/vatreport"
	"app/support/tax/country"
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

func GermanVAT(ctx context.Context, accountID int64, year, month, months int, cash bool) (vatreport.Report, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return vatreport.Report{}, err
	}
	return GermanVATForCompany(ctx, company, year, month, months, cash)
}

func GermanVATForCompany(ctx context.Context, company models.Company, year, month, months int, cash bool) (vatreport.Report, error) {
	if company.Country != l10n.DE.String() {
		return vatreport.Report{}, ErrCountryUnsupported
	}
	p := vatreport.Period{Year: year, Month: month, Months: months, Cash: cash, Worksheet: true, SmallBusiness: !company.VatPayer()}
	if !p.Valid() {
		return vatreport.Report{}, errVatPeriodInvalid
	}
	return germanVAT(ctx, company.AccountID, p)
}

func receiptQuotes(ctx context.Context, accountID int64, p vatreport.Period) (map[vatreport.MonthlyRate]num.Amount, error) {
	from := date.Date{Year: p.Year, Month: time.Month(p.Month), Day: 1}
	to := from.AddMonths(p.Months)
	const query = `
 select distinct date_trunc('month',p.paid_on)::date as month, i.currency
 from invoice_payments p join invoices i on i.id=p.invoice_id
 where i.account_id=? and i.currency<>'EUR' and p.tax_document_id is null and p.paid_on>=? and p.paid_on<?
 union
 select distinct date_trunc('month',p.paid_on)::date, e.currency
 from expense_payments p join expenses e on e.id=p.expense_id
 where e.account_id=? and e.currency<>'EUR' and e.eu_purchase=? and p.paid_on<?
 and coalesce(e.taxable_fulfillment_due,e.issued_on)>=?`
	needed, err := db.Select[vatreport.MonthlyRate](ctx, query, accountID, from, to, accountID, models.EUService, to, from)
	if err != nil {
		return nil, err
	}
	quotes := make(map[vatreport.MonthlyRate]num.Amount, len(needed))
	for _, rate := range needed {
		quote, err := de.MonthlyQuote(ctx, rate.Month, rate.Currency)
		if errors.Is(err, country.ErrNoExchangeRate) {
			continue
		}
		if err != nil {
			laravel.Report(ctx, fmt.Errorf("VAT worksheet rate for %s in %s: %w", rate.Currency, rate.Month.Format("2006-01"), err))
			return quotes, nil
		}
		quotes[rate] = quote
	}
	return quotes, nil
}

func germanVAT(ctx context.Context, accountID int64, p vatreport.Period) (vatreport.Report, error) {
	p.AsOf = models.Today(ctx)
	if p.Worksheet {
		quotes, err := receiptQuotes(ctx, accountID, p)
		if err != nil {
			return vatreport.Report{}, err
		}
		p.Quotes = quotes
	}
	from := date.Date{Year: p.Year - 1, Month: 1, Day: 1}
	to := from.AddYears(2)
	report := vatreport.New(p)

	type payment struct {
		PaidOn date.Date       `json:"paid_on"`
		Amount numeric.Decimal `json:"amount"`
	}
	type document struct {
		Invoice  *db.JSON[models.Invoice]
		Expense  *db.JSON[models.Expense]
		Payments *db.JSON[[]payment]
	}
	const query = `
 with sales as (
 select i.id, i.number, i.document_type, i.issued_on, i.taxable_fulfillment_due, i.currency, i.exchange_rate,
 i.supplier, i.client, i.total, i.subtotal_local, i.advances_total, i.advances, i.vat_rows,
 i.vat_rows_after_advances, i.transferred_tax_liability, i.vat_turnover_class, i.lines, i.line_summaries
 from invoices i
 where i.account_id=? and ` + liveInvoice + ` and i.status<>?
 and (i.issued_on>=? and i.issued_on<? or i.taxable_fulfillment_due>=? and i.taxable_fulfillment_due<?
 or exists (select from invoice_payments p where p.invoice_id=i.id and p.paid_on>=? and p.paid_on<?))
 ), purchases as (
 select e.id, e.number, e.total, e.currency, e.exchange_rate, e.issued_on, e.taxable_fulfillment_due, e.received_on, e.supplier, e.lines,
 e.vat_total_local, e.subtotal_local, e.vat_deduction_percent, e.vat_rows, e.vat_payer, e.eu_purchase, e.transferred_tax_liability
 from expenses e
 where ? and e.account_id=? and ` + liveExpense + `
 and (e.issued_on>=? and e.issued_on<? or e.taxable_fulfillment_due>=? and e.taxable_fulfillment_due<?
 or e.received_on>=? and e.received_on<? or exists (select from expense_payments p where p.expense_id=e.id and p.paid_on>=? and p.paid_on<?))
 )
 (select row_to_json(i) as invoice, null::json as expense,
 (select json_agg(json_build_object('paid_on',p.paid_on,'amount',p.amount) order by p.paid_on,p.id)
 from invoice_payments p where p.invoice_id=i.id and p.paid_on<? and p.tax_document_id is null) as payments
 from sales i order by i.id)
 union all
 (select null::json, row_to_json(e),
 (select json_agg(json_build_object('paid_on',p.paid_on,'amount',p.amount) order by p.paid_on,p.id)
 from expense_payments p where p.expense_id=e.id and p.paid_on<? and e.eu_purchase=?) from purchases e order by e.id)`
	for row, err := range db.Cursor[document](ctx, query, accountID, models.InvoiceCancelled, from, to, from, to, from, to, p.Worksheet, accountID, from, to, from, to, from, to, from, to, to, to, models.EUService) {
		if err != nil {
			return vatreport.Report{}, err
		}
		var payments []vatreport.Receipt
		if row.Payments != nil {
			for _, r := range row.Payments.V {
				payments = append(payments, vatreport.Receipt{PaidOn: r.PaidOn, Amount: money.MustAmount(r.Amount)})
			}
		}
		if row.Expense != nil {
			report.AddPurchase(row.Expense.V, payments)
		} else {
			report.AddSale(row.Invoice.V, payments)
		}
	}
	return report.Finish(), nil
}
