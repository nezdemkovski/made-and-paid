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

	"app/models"
	"app/services"
	"app/support/apierr"
	"app/support/documents"
	"app/support/money"
	"app/support/tax/countries/de/accounting"
	"app/support/tax/countries/de/vatreport"
	"app/support/tax/reports"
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

const turnoverExclusionNotice = "Als vom Gesamtumsatz nach § 19 UStG ausgenommen markiert. "

func excludedSmallSale(small bool, class *reports.TurnoverClass) bool {
	return small && class != nil && *class == reports.TurnoverExcluded
}

type germanEvidence struct {
	Document  string
	Account   string
	Party     string
	Reference string
	Original  string
	Amount    string
	Files     []string
	Review    string `json:"Review,omitempty"`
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
	snapshot, err := datevDocuments(ctx, accountID, from, to)
	if err != nil {
		return nil, err
	}
	const maxSources = 128 << 20
	remaining := int64(maxSources)
	var out bytes.Buffer
	archive := zip.NewWriter(&out)
	var records []germanEvidence
	record := func(d accounting.Document, path string, files []string, review string) {
		records = append(records, germanEvidence{path, d.Account(), d.Party, d.Number, d.Original, accounting.GermanMoney(d.Total), files, review})
	}
	for _, i := range snapshot.invoices {
		if i.DocumentType == models.DocumentTypeProforma {
			continue
		}
		d := accounting.Document{ID: i.ID, Contact: snapshot.accounts[ValueOr(i.ContactID, 0)], Number: ValueOr(i.Number, ""), Date: i.IssuedOn.String(), Party: i.Client.V.Name, Small: i.Supplier.V.SmallBusiness, Total: money.MustAmount(i.Total), Splits: accounting.PostingSplits(i.VatRows.V, i.Total, i.VatTotal)}
		review := errGermanReview.With("kind", vatreport.Invoice).With("id", i.ID)
		page := documents.PageInput{Invoice: i, Appearance: invoiceRenderLook(i, snapshot.look)}
		if i.DocumentType == models.DocumentTypeCorrection {
			if i.CorrectedInvoiceID == nil {
				return nil, review
			}
			page.Corrects = snapshot.originals[*i.CorrectedInvoiceID]
			if page.Corrects == nil {
				return nil, review
			}
			d.Original = ValueOr(page.Corrects.Number, "")
			if d.Original == "" {
				return nil, review
			}
		}
		if i.Currency != "EUR" || i.DocumentType == models.DocumentTypeTaxDocument || !i.AdvancesTotal.IsZero() || i.TransferredTaxLiability || !batch.Add(d) {
			return nil, review
		}
		html, err := renderDocumentPage(ctx, snapshot.company, page, nil)
		if err != nil {
			return nil, err
		}
		pdf, err := services.From(ctx).Pdf.Convert(ctx, html)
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
		notice := ""
		if excludedSmallSale(d.Small, i.VATTurnoverClass) {
			notice = turnoverExclusionNotice + "Erlöskonto prüfen"
		}
		record(d, path, []string{path + ".pdf"}, notice)
	}
	for _, e := range snapshot.expenses {
		d := accounting.Document{ID: e.ID, Contact: snapshot.accounts[ValueOr(e.ContactID, 0)], Number: ValueOr(e.OriginalNumber, ValueOr(e.Number, "")), Date: e.IssuedOn.String(), Expense: true, InputVAT: e.VatPayer, Total: money.MustAmount(e.Total), Splits: accounting.PostingSplits(e.VatRows.V, e.Total, e.VatTotal)}
		supplierCountry := ""
		if e.Supplier != nil {
			supplierCountry = ValueOr(e.Supplier.V.Country, "")
			d.Party = e.Supplier.V.Name
		}
		if d.InputVAT && !accounting.DomesticInputVAT(supplierCountry, money.MustAmount(e.VatTotal), e.VatRows.V...) {
			return nil, errGermanReview.With("kind", vatreport.Expense).With("id", e.ID)
		}
		if e.Currency != "EUR" || !e.TaxDeductible || e.IncomeTaxCost != nil || e.TransferredTaxLiability || ValueOr(e.VATDeductionPercent, 100) != 100 || e.VATCoefficient != nil || !batch.Add(d) {
			return nil, errGermanReview.With("kind", vatreport.Expense).With("id", e.ID)
		}
		path := fmt.Sprintf("expenses/%d", e.ID)
		var names []string
		for _, file := range snapshot.files[e.ID] {
			remaining -= int64(file.Size)
			if remaining < 0 {
				return nil, errGermanReview.With("kind", vatreport.Expense).With("id", e.ID)
			}
			name := fmt.Sprintf("%s/%d-%s", path, file.ID, SafeFileName(file.Name))
			if err := copyExportAttachment(ctx, archive, file, name); err != nil {
				return nil, err
			}
			names = append(names, name)
		}
		record(d, path, names, "")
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

type datevSnapshot struct {
	company   models.Company
	look      models.Appearance
	invoices  []models.Invoice
	expenses  []models.Expense
	accounts  map[int64]int64
	originals map[int64]*documents.Corrected
	files     map[int64][]models.File
}

func datevDocuments(ctx context.Context, accountID int64, from, to string) (datevSnapshot, error) {
	if db.From(ctx).InTransaction() {
		return readDATEVDocuments(ctx, accountID, from, to)
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (datevSnapshot, error) {
		if _, err := db.Exec(ctx, "set transaction isolation level repeatable read, read only"); err != nil {
			return datevSnapshot{}, err
		}
		return readDATEVDocuments(ctx, accountID, from, to)
	})
}

func readDATEVDocuments(ctx context.Context, accountID int64, from, to string) (datevSnapshot, error) {
	var s datevSnapshot
	var err error
	s.company, err = CompanyOf(ctx, accountID)
	if err != nil {
		return s, err
	}
	looks, err := model.Query[models.Appearance]().WhereEq("account_id", accountID).Get(ctx)
	if err != nil {
		return s, err
	}
	s.look = models.DefaultAppearance(accountID)
	if len(looks) > 0 {
		s.look = looks[0]
	}
	s.invoices, err = model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereEq("draft", false).WhereNull("deleted_at").WhereNull("cancelled_at").WhereGe("issued_on", from).WhereLt("issued_on", to).OrderBy("id").Get(ctx)
	if err != nil {
		return s, err
	}
	s.expenses, err = model.Query[models.Expense]().WhereEq("account_id", accountID).WhereEq("draft", false).WhereNull("deleted_at").WhereGe("issued_on", from).WhereLt("issued_on", to).OrderBy("id").Get(ctx)
	if err != nil {
		return s, err
	}
	var ids, contacts, originals []int64
	for _, i := range s.invoices {
		contacts = append(contacts, ValueOr(i.ContactID, 0))
		if i.CorrectedInvoiceID != nil {
			originals = append(originals, *i.CorrectedInvoiceID)
		}
	}
	for _, e := range s.expenses {
		ids = append(ids, e.ID)
		contacts = append(contacts, ValueOr(e.ContactID, 0))
	}
	if len(contacts) > 0 {
		numbers, err := db.Table("datev_accounts").WhereEq("account_id", accountID).WhereIn("contact_id", contacts).Select("contact_id", "ordinal").Get[struct{ ContactID, Ordinal int64 }](ctx)
		if err != nil {
			return s, err
		}
		s.accounts = make(map[int64]int64, len(numbers))
		for _, num := range numbers {
			s.accounts[num.ContactID] = num.Ordinal
		}
	}
	if len(originals) > 0 {
		rows, err := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereIn("id", originals).Select("id", "number", "issued_on").Get[models.Invoice](ctx)
		if err != nil {
			return s, err
		}
		s.originals = make(map[int64]*documents.Corrected, len(rows))
		for _, r := range rows {
			s.originals[r.ID] = &documents.Corrected{Number: r.Number, IssuedOn: r.IssuedOn}
		}
	}
	if len(ids) > 0 {
		files, err := expenseAttachments(ids).WhereEq("account_id", accountID).Get(ctx)
		if err != nil {
			return s, err
		}
		s.files = make(map[int64][]models.File)
		for _, f := range files {
			s.files[*f.ExpenseID] = append(s.files[*f.ExpenseID], f)
		}
	}
	return s, nil
}
