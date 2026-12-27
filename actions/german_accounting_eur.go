package actions

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/money"
	"app/support/tax/countries/de/accounting"
	"app/support/tax/countries/de/vatreport"
	"app/support/tax/reports"
)

type germanCashRow struct {
	Expense                                bool
	TurnoverClass                          *reports.TurnoverClass
	SupplierCountry                        string
	ID, Payment                            int64
	PaidOn                                 date.Date
	Gross, Tax, Before, Paid               numeric.Decimal
	Small, Taxable, Supported, HasZeroRate bool
	InputBands                             db.JSON[[]models.VatRow]
	Tags                                   db.JSON[[]string]
}

func GermanEUR(ctx context.Context, accountID int64, year int) ([]byte, error) {
	if err := checkGermanPeriod(ctx, accountID, year); err != nil {
		return nil, err
	}
	from := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(1, 0, 0)
	if today := models.Today(ctx); today.Year == year {
		to = today.AddDays(1).In(time.UTC)
	}
	rows, err := db.Select[germanCashRow](ctx, `with payments as (
 select false as expense,'' as supplier_country,i.id,p.id as payment,p.paid_on,i.total as gross,i.vat_total as tax,p.amount as paid,
 coalesce((i.supplier->>'small_business')::boolean,false) as small, i.vat_turnover_class as turnover_class,
 exists(select from jsonb_array_elements(i.vat_rows) r where (r->>'rate')::numeric<>0) as taxable,
 '[]'::jsonb as input_bands,
 i.currency='EUR' and i.advances_total=0 and i.document_type in (?,?) as supported,
 exists(select from jsonb_array_elements(i.lines) l where (l->>'vat_rate')::numeric=0) as has_zero_rate
 from invoice_payments p join invoices i on i.id=p.invoice_id
 where i.account_id=? and not i.draft and i.deleted_at is null and i.cancelled_at is null and p.paid_on<?
 union all
 select true,coalesce(e.supplier->>'country',''),e.id,p.id,p.paid_on,e.total,case when e.vat_payer then e.vat_total else 0 end,p.amount,false,null,false,
 case when e.vat_payer then e.vat_rows else '[]'::jsonb end,
 e.currency='EUR' and e.income_tax_cost is null and coalesce(e.vat_deduction_percent,100)=100 and e.vat_coefficient is null and not e.transferred_tax_liability,false
 from expense_payments p join expenses e on e.id=p.expense_id
 where e.account_id=? and not e.draft and e.deleted_at is null and e.tax_deductible and p.paid_on<?
 ),running as (
 select *,coalesce(sum(paid) over(partition by expense,id order by paid_on,payment rows between unbounded preceding and 1 preceding),0) as before
 from payments)
 select running.*,case when expense then
 (select coalesce(json_agg(t.name),'[]') from expense_tag et join tags t on t.id=et.tag_id where et.expense_id=running.id)
 else '[]'::json end as tags from running where paid_on>=? order by paid_on,expense,id,payment`, models.DocumentTypeInvoice, models.DocumentTypeCorrection, accountID, to.Format(time.DateOnly), accountID, to.Format(time.DateOnly), from.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errGermanEmpty
	}
	var statement accounting.Statement
	var detail bytes.Buffer
	detail.WriteString("Zahlungstag;Art;Beleg-ID;Zahlungs-ID;Kennzahl;Betrag ohne abziehbare oder vereinnahmte Steuer;Steuer;Zahlung;Prüfung\r\n")
	for _, r := range rows {
		field := accounting.Taxable
		kind := vatreport.Invoice
		if r.Expense {
			kind = vatreport.Expense
			var valid bool
			field, valid = accounting.ExpenseField(r.Tags.V)
			if !valid || !accounting.DomesticInputVAT(r.SupplierCountry, money.MustAmount(r.Tax), r.InputBands.V...) {
				return nil, errGermanReview.With("kind", kind).With("id", r.ID)
			}
		} else if r.Small {
			field = accounting.Small
		} else if !r.Taxable {
			field = accounting.Exempt
		}
		if !r.Supported || r.Taxable && r.HasZeroRate {
			return nil, errGermanReview.With("kind", kind).With("id", r.ID)
		}
		c := accounting.Cash{Field: field, Gross: money.MustAmount(r.Gross), VAT: money.MustAmount(r.Tax), Before: money.MustAmount(r.Before), Paid: money.MustAmount(r.Paid)}
		net, vat, ok := statement.Add(c, r.Expense)
		if !ok {
			return nil, errGermanReview.With("kind", kind).With("id", r.ID)
		}
		var review []string
		if accounting.ReviewPaymentDate(r.PaidOn) {
			review = append(review, "§ 11 EStG")
		}
		if excludedSmallSale(r.Small, r.TurnoverClass) {
			review = append(review, turnoverExclusionNotice+"Kennzahl 119 prüfen")
		}
		fmt.Fprintf(&detail, "%s;%s;%d;%d;%s;%s;%s;%s;%s\r\n", r.PaidOn.String(), kind, r.ID, r.Payment, field, accounting.GermanMoney(net), accounting.GermanMoney(vat), accounting.GermanMoney(c.Paid), strings.Join(review, ", "))
	}
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	if err := writeArchiveEntry(archive, "Anlage-EUER.csv", bytes.NewBufferString(statement.Worksheet(year))); err != nil {
		return nil, err
	}
	if err := writeArchiveEntry(archive, "Zahlungen.csv", &detail); err != nil {
		return nil, err
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
