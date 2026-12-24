package actions

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/tax/countries/de/accounting"
)

var (
	errGermanPeriod = apierr.New(422, "GERMAN_ACCOUNTING_PERIOD", "Select a supported German reporting period.")
	errGermanReview = apierr.New(422, "GERMAN_ACCOUNTING_REVIEW", "Review the source document and accounting treatment before export.")
	errGermanEmpty  = apierr.New(422, "GERMAN_ACCOUNTING_EMPTY", "No eligible transactions in this period.")
)

func checkGermanPeriod(ctx context.Context, id int64, year int) error {
	c, err := CompanyOf(ctx, id)
	if err != nil {
		return err
	}
	if c.Country != "DE" {
		return ErrCountryUnsupported
	}
	if year > models.Today(ctx).Year || year != 2025 && year != 2026 {
		return errGermanPeriod
	}
	return nil
}

func postingSplits(rows []models.VatRow, total, vat numeric.Decimal) []accounting.Split {
	if len(rows) == 0 && vat.IsZero() {
		return []accounting.Split{{Rate: "0", Gross: money.MustAmount(total)}}
	}
	var result []accounting.Split
	for _, r := range rows {
		result = append(result, accounting.Split{Rate: money.Plain(r.Rate), Gross: money.MustAmount(r.Total), VAT: money.MustAmount(r.Vat)})
	}
	return result
}

type germanEvidence struct {
	Document  string
	Account   string
	Party     string
	Reference string
	Original  string
	Amount    string
	Files     []string
}

func GermanDATEV(ctx context.Context, accountID int64, year, month int, chart, advisor, client string) ([]byte, error) {
	err := checkGermanPeriod(ctx, accountID, year)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	if month < 1 || month > 12 || year == today.Year && month > int(today.Month) {
		return nil, errGermanPeriod
	}
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	batch := accounting.Batch{Settings: accounting.Settings{Chart: accounting.Chart(chart), Advisor: advisor, Client: client, Start: start}}
	if !batch.Valid() {
		return nil, apierr.New(422, "GERMAN_DATEV_SETTINGS", "Check the chart and DATEV advisor and client numbers.")
	}
	from, to := start.Format(time.DateOnly), start.AddDate(0, 1, 0).Format(time.DateOnly)
	invoices, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereEq("draft", false).WhereNull("deleted_at").WhereNull("cancelled_at").WhereGe("issued_on", from).WhereLt("issued_on", to).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	expenses, err := model.Query[models.Expense]().WhereEq("account_id", accountID).WhereEq("draft", false).WhereNull("deleted_at").WhereGe("issued_on", from).WhereLt("issued_on", to).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	numbers, err := db.Select[struct {
		ContactID int64
		Ordinal   int64
	}](ctx, `select contact_id,ordinal from datev_accounts where account_id=? and ordinal<=29999`, accountID)
	if err != nil {
		return nil, err
	}
	accounts := make(map[int64]int64, len(numbers))
	for _, num := range numbers {
		accounts[num.ContactID] = num.Ordinal
	}
	const maxSources = 128 << 20
	remaining := int64(maxSources)
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	var records []germanEvidence
	record := func(d accounting.Document, path string, files []string) {
		records = append(records, germanEvidence{path, d.Account(), d.Party, d.Number, d.Original, accounting.GermanMoney(d.Total), files})
	}
	for _, i := range invoices {
		if i.DocumentType == models.DocumentTypeProforma {
			continue
		}
		d := accounting.Document{ID: i.ID, Contact: accounts[ValueOr(i.ContactID, 0)], Number: ValueOr(i.Number, ""), Date: i.IssuedOn.String(), Party: i.Client.V.Name, Small: i.Supplier.V.SmallBusiness, Total: money.MustAmount(i.Total), Splits: postingSplits(i.VatRows.V, i.Total, i.VatTotal)}
		review := errGermanReview.With("kind", "invoice").With("id", i.ID)
		if i.DocumentType == models.DocumentTypeCorrection {
			if i.CorrectedInvoiceID == nil {
				return nil, review
			}
			original, err := Find[models.Invoice](ctx, accountID, *i.CorrectedInvoiceID)
			if err != nil {
				return nil, err
			}
			d.Original = ValueOr(original.Number, "")
			if d.Original == "" {
				return nil, review
			}
		}
		if i.Currency != "EUR" || i.DocumentType == models.DocumentTypeTaxDocument || !i.AdvancesTotal.IsZero() || i.TransferredTaxLiability || !batch.Add(d) {
			return nil, review
		}
		pdf, _, err := InvoicePDF(ctx, i)
		if err != nil {
			return nil, err
		}
		remaining -= int64(len(pdf))
		if remaining < 0 {
			return nil, review
		}
		path := fmt.Sprintf("invoices/%d", i.ID)
		if err := writeArchiveEntry(archive, path+".pdf", bytes.NewReader(pdf)); err != nil {
			return nil, err
		}
		record(d, path, []string{path + ".pdf"})
	}
	for _, e := range expenses {
		d := accounting.Document{ID: e.ID, Contact: accounts[ValueOr(e.ContactID, 0)], Number: ValueOr(e.OriginalNumber, ValueOr(e.Number, "")), Date: e.IssuedOn.String(), Expense: true, InputVAT: e.VatPayer, Total: money.MustAmount(e.Total), Splits: postingSplits(e.VatRows.V, e.Total, e.VatTotal)}
		if e.Supplier != nil {
			d.Party = e.Supplier.V.Name
		}
		if e.Currency != "EUR" || !e.TaxDeductible || e.IncomeTaxCost != nil || e.TransferredTaxLiability || ValueOr(e.VATDeductionPercent, 100) != 100 || e.VATCoefficient != nil || !batch.Add(d) {
			return nil, errGermanReview.With("kind", "expense").With("id", e.ID)
		}
		files, err := expenseAttachments([]int64{e.ID}).WhereEq("account_id", accountID).Get(ctx)
		if err != nil {
			return nil, err
		}
		path := fmt.Sprintf("expenses/%d", e.ID)
		var names []string
		for _, file := range files {
			remaining -= int64(file.Size)
			if remaining < 0 {
				return nil, errGermanReview.With("kind", "expense").With("id", e.ID)
			}
			name := fmt.Sprintf("%s/%d-%s", path, file.ID, SafeFileName(file.Name))
			if err := copyExportAttachment(ctx, archive, file, name); err != nil {
				return nil, err
			}
			names = append(names, name)
		}
		record(d, path, names)
	}
	if batch.Count == 0 {
		return nil, errGermanEmpty
	}
	data, err := batch.Encode(date.Now(ctx))
	if err != nil {
		return nil, err
	}
	if err := writeArchiveEntry(archive, "EXTF_Buchungsstapel.csv", bytes.NewReader(data)); err != nil {
		return nil, err
	}
	manifest, err := json.MarshalIndent(map[string]any{"chart": chart, "from": from, "through": start.AddDate(0, 1, -1).Format(time.DateOnly), "sales_eur": accounting.GermanMoney(batch.Sales), "expenses_eur": accounting.GermanMoney(batch.Purchases), "postings": batch.Count, "documents": records}, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := writeArchiveEntry(archive, "reconciliation.json", bytes.NewReader(manifest)); err != nil {
		return nil, err
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
