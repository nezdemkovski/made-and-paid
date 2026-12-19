package feature_test

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"go.laravel.com/laraveltest"
)

const documentCasesFile = "../../support/documents/testdata/document-cases.json"

type caseLine struct {
	Name      string      `json:"name"`
	Quantity  json.Number `json:"quantity"`
	UnitName  string      `json:"unitName"`
	UnitPrice json.Number `json:"unitPrice"`
	VatRate   json.Number `json:"vatRate"`
}

type casePayment struct {
	AmountLocal json.Number `json:"amountLocal"`
	PaidOn      string      `json:"paidOn"`
	Amount      json.Number `json:"amount"`
	MarkAsPaid  *bool       `json:"markAsPaid"`
}

type caseInput struct {
	SupplyCode              string        `json:"supplyCode"`
	Client                  string        `json:"client"`
	Supplier                string        `json:"supplier"`
	IssuedOn                string        `json:"issuedOn"`
	DueOn                   string        `json:"dueOn"`
	Lines                   []caseLine    `json:"lines"`
	VatPriceMode            string        `json:"vatPriceMode"`
	RoundTotal              bool          `json:"roundTotal"`
	Currency                string        `json:"currency"`
	ExchangeRate            json.Number   `json:"exchangeRate"`
	TransferredTaxLiability bool          `json:"transferredTaxLiability"`
	DocumentType            string        `json:"documentType"`
	ProformaFollowup        string        `json:"proformaFollowup"`
	OriginalNumber          string        `json:"originalNumber"`
	TaxDeductible           *bool         `json:"taxDeductible"`
	Payments                []casePayment `json:"payments"`
	FinalInvoice            *caseInput    `json:"finalInvoice"`
	Corrects                string        `json:"corrects"`
	Note                    string        `json:"note"`
}

type documentCase struct {
	Key      string    `json:"key"`
	Input    caseInput `json:"input"`
	Observed struct {
		DiscountLines []caseLine `json:"discountLines"`
	} `json:"observed"`
}

type caseParty struct {
	Name           string `json:"name"`
	RegistrationNo string `json:"registrationNo"`
	VatNo          string `json:"vatNo"`
	OurVatNo       string `json:"ourVatNo"`
	Country        string `json:"country"`
	Street         string `json:"street"`
	City           string `json:"city"`
	Zip            string `json:"zip"`
}

type ranked struct {
	Name   string      `json:"name"`
	Amount json.Number `json:"amount"`
	Count  int         `json:"count"`
}

type documentCases struct {
	Parties     map[string]caseParty `json:"parties"`
	Invoices    []documentCase       `json:"invoices"`
	Expenses    []documentCase       `json:"expenses"`
	Reports2025 struct {
		ByIssue         monthsFigures `json:"byIssue"`
		ByTaxable       monthsFigures `json:"byTaxable"`
		ByPaid          monthsFigures `json:"byPaid"`
		Cashflow        monthsFigures `json:"cashflow"`
		ByIssueQuarters struct {
			Quarters map[string][2]json.Number `json:"quarters"`
		} `json:"byIssueQuarters"`
		Rankings rankedFixture `json:"rankings"`
		Ours     struct {
			Suppliers json.Number `json:"suppliers"`
			Creditors json.Number `json:"creditors"`
		} `json:"ours"`
	} `json:"reports2025"`
	VatPayer struct {
		Parties    map[string]caseParty `json:"parties"`
		Invoices   []documentCase       `json:"invoices"`
		Proforma   documentCase         `json:"proforma"`
		Correction documentCase         `json:"correction"`
		Expenses   []documentCase       `json:"expenses"`
		Reports    struct {
			October  map[string][2]json.Number `json:"october"`
			Rankings rankedFixture             `json:"rankings"`
			Ours     struct {
				OctoberIncome   json.Number `json:"octoberIncome"`
				CustomersAsseco json.Number `json:"customersAsseco"`
				DebtorsAsseco   json.Number `json:"debtorsAsseco"`
			} `json:"ours"`
			OursCreditors struct {
				Extra []ranked `json:"extra"`
			} `json:"oursCreditors"`
		} `json:"reports2024"`
		VatStatement struct {
			Period    string `json:"period"`
			VatReturn struct {
				EuSupplies      json.Number `json:"euSupplies"`
				OutputVat       json.Number `json:"outputVat"`
				Deduction       json.Number `json:"deduction"`
				OwnTax          json.Number `json:"ownTax"`
				ExcessDeduction json.Number `json:"excessDeduction"`
			} `json:"vatReturn"`
			Recapitulative []struct {
				Country string      `json:"country"`
				Code    string      `json:"code"`
				Count   int         `json:"count"`
				Amount  json.Number `json:"amount"`
			} `json:"recapitulative"`
			ControlStatement struct {
				A1 []vatBand `json:"A.1"`
				A2 []vatBand `json:"A.2"`
				B1 []vatBand `json:"B.1"`
				B2 []vatBand `json:"B.2"`
				B3 struct {
					Base21 json.Number `json:"base21"`
					Vat21  json.Number `json:"vat21"`
					Base12 json.Number `json:"base12"`
					Vat12  json.Number `json:"vat12"`
				} `json:"B.3"`
			} `json:"controlStatement"`
		} `json:"vatStatementOctober2024"`
	} `json:"vatPayer"`
}

type rankedFixture struct {
	Customers []ranked `json:"customers"`
	Debtors   []ranked `json:"debtors"`
	Suppliers []ranked `json:"suppliers"`
	Creditors []ranked `json:"creditors"`
}

func (r rankedFixture) of(kind string) []ranked {
	return map[string][]ranked{"customers": r.Customers, "debtors": r.Debtors, "suppliers": r.Suppliers, "creditors": r.Creditors}[kind]
}

type vatBand struct {
	Base json.Number `json:"base"`
	Vat  json.Number `json:"vat"`
}

type monthsFigures struct {
	Months map[string][2]json.Number `json:"months"`
	Totals [3]json.Number            `json:"totals"`
}

func loadDocumentCases(t *testing.T) documentCases {
	t.Helper()
	data, err := os.ReadFile(documentCasesFile)
	if err != nil {
		t.Fatal(err)
	}
	var f documentCases
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func caseLines(lines []caseLine) []any {
	out := make([]any, 0, len(lines))
	for _, l := range lines {
		out = append(out, map[string]any{
			"name": l.Name, "quantity": l.Quantity.String(), "unit_name": l.UnitName,
			"unit_price": l.UnitPrice.String(), "vat_rate": l.VatRate.String(),
		})
	}
	return out
}

func caseDocumentForm(in caseInput) map[string]any {
	form := map[string]any{
		"issued_on": in.IssuedOn, "taxable_fulfillment_due": in.IssuedOn, "lines": caseLines(in.Lines), "round_total": in.RoundTotal,
	}
	if in.VatPriceMode != "" {
		form["vat_price_mode"] = in.VatPriceMode
	}
	if in.SupplyCode != "" {
		form["reverse_charge_code"] = in.SupplyCode
	}
	if in.TransferredTaxLiability {
		form["transferred_tax_liability"] = true
	}
	if in.Currency != "" {
		form["currency"], form["exchange_rate"] = in.Currency, in.ExchangeRate.String()
	}
	return form
}

func casePaymentForm(p casePayment) map[string]any {
	form := map[string]any{"paid_on": p.PaidOn, "amount": p.Amount.String()}
	if p.AmountLocal != "" {
		form["local_amount"] = p.AmountLocal.String()
	}
	if p.MarkAsPaid != nil {
		form["mark_as_paid"] = *p.MarkAsPaid
	}
	return form
}

func addCaseParties(t *testing.T, client *laraveltest.Client, parties map[string]caseParty) map[string]int64 {
	t.Helper()
	ids := map[string]int64{}
	for key, p := range parties {
		vatNo := p.VatNo
		if p.OurVatNo != "" {
			vatNo = p.OurVatNo
		}
		fields := map[string]any{"name": p.Name, "country": p.Country}
		if p.RegistrationNo != "" {
			fields["identities"] = ico(p.RegistrationNo)
		}
		for k, v := range map[string]string{"vat_no": vatNo, "street": p.Street, "city": p.City, "zip": p.Zip} {
			if v != "" {
				fields[k] = v
			}
		}
		ids[key] = addContact(t, client, fields).ID
	}
	return ids
}

func issueCase(t *testing.T, client *laraveltest.Client, contacts map[string]int64, c documentCase) invoiceView {
	t.Helper()
	form := caseDocumentForm(c.Input)
	form["contact_id"] = contacts[c.Input.Client]
	if len(c.Observed.DiscountLines) > 0 {
		form["lines"] = append(form["lines"].([]any), caseLines(c.Observed.DiscountLines)...)
	}
	if c.Input.DocumentType != "" {
		form["document_type"] = c.Input.DocumentType
	}
	if c.Input.ProformaFollowup != "" {
		form["proforma_followup"] = c.Input.ProformaFollowup
	}
	inv := issue(t, client, form)
	for _, p := range c.Input.Payments {
		submit(t, client, http.MethodPost, "/invoices/"+itoa(inv.ID)+"/payments", casePaymentForm(p)).AssertRedirect("/invoices/" + itoa(inv.ID))
	}
	if f := c.Input.FinalInvoice; f != nil {
		final := prefilled(t, client, "/invoices/create?proforma_id="+itoa(inv.ID))
		final["issued_on"], final["taxable_fulfillment_due"] = f.IssuedOn, f.IssuedOn
		if len(f.Lines) > 0 {
			final["lines"] = caseLines(f.Lines)
		}
		issue(t, client, final)
	}
	return inv
}

func prefilled(t *testing.T, client *laraveltest.Client, path string) map[string]any {
	t.Helper()
	return client.Get(path).AssertOK().Prop[map[string]any]("values")
}

func recordCase(t *testing.T, client *laraveltest.Client, contacts map[string]int64, c documentCase) expenseView {
	t.Helper()
	form := caseDocumentForm(c.Input)
	form["contact_id"], form["received_on"], form["due_on"] = contacts[c.Input.Supplier], c.Input.IssuedOn, c.Input.DueOn
	if c.Input.OriginalNumber != "" {
		form["original_number"] = c.Input.OriginalNumber
	}
	if c.Input.TaxDeductible != nil {
		form["tax_deductible"] = *c.Input.TaxDeductible
	}
	e := record(t, client, form)
	for _, p := range c.Input.Payments {
		submit(t, client, http.MethodPost, "/expenses/"+itoa(e.ID)+"/payments", casePaymentForm(p)).AssertRedirect("/expenses/" + itoa(e.ID))
	}
	return e
}

func nonPayerBooks2025(t *testing.T, f documentCases) *laraveltest.Client {
	t.Helper()
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-01"))
	contacts := addCaseParties(t, client, f.Parties)
	for _, c := range f.Invoices {
		issueCase(t, client, contacts, c)
	}
	for _, c := range f.Expenses {
		recordCase(t, client, contacts, c)
	}
	return client
}

func vatPayerBooks2024(t *testing.T, f documentCases) *laraveltest.Client {
	t.Helper()
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-01"))
	becomeVatPayer(t, client)
	parties := map[string]caseParty{}
	for k, p := range f.Parties {
		parties[k] = p
	}
	for k, p := range f.VatPayer.Parties {
		parties[k] = p
	}
	contacts := addCaseParties(t, client, parties)
	invoices := map[string]int64{}
	for _, c := range f.VatPayer.Invoices {
		c.Observed.DiscountLines = nil
		invoices[c.Key] = issueCase(t, client, contacts, c).ID
	}
	p := f.VatPayer.Proforma
	p.Input.DocumentType = "proforma"
	finalOn := p.Input.FinalInvoice.IssuedOn
	p.Input.FinalInvoice = nil
	proforma := issueCase(t, client, contacts, p)
	final := prefilled(t, client, "/invoices/create?proforma_id="+itoa(proforma.ID))
	final["issued_on"], final["taxable_fulfillment_due"] = finalOn, finalOn
	issue(t, client, final)

	c := f.VatPayer.Correction.Input
	correction := prefilled(t, client, "/invoices/create?correction_of="+itoa(invoices[c.Corrects]))
	correction["issued_on"], correction["taxable_fulfillment_due"], correction["note"], correction["lines"] = c.IssuedOn, c.IssuedOn, c.Note, caseLines(c.Lines)
	issue(t, client, correction)

	for _, e := range f.VatPayer.Expenses {
		recordCase(t, client, contacts, e)
	}
	return client
}
