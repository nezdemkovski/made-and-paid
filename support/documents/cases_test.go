package documents_test

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/languages"
	"app/languages/languagestest"
	"app/models"
	"app/support/documents"
)

var update = flag.Bool("update", false, "write the document cases of support/tax from document-cases.json")

const taxCases = "../tax/documents/testdata/cases"

type kind string

const (
	invoiceKind  kind = "invoice"
	estimateKind kind = "estimate"
	expenseKind  kind = "expense"
)

type fixtureParty struct {
	Name     string `json:"name"`
	Country  string `json:"country"`
	VatNo    string `json:"vatNo"`
	OurVatNo string `json:"ourVatNo"`
}

type fixtureLine struct {
	Name      string          `json:"name"`
	Quantity  numeric.Decimal `json:"quantity"`
	UnitName  string          `json:"unitName"`
	UnitPrice numeric.Decimal `json:"unitPrice"`
	VatRate   numeric.Decimal `json:"vatRate"`
}

type fixtureVatRow struct {
	Rate     json.Number `json:"rate"`
	Base     json.Number `json:"base"`
	Vat      json.Number `json:"vat"`
	VatLocal json.Number `json:"vatLocal"`
}

type figures struct {
	Subtotal      json.Number     `json:"subtotal"`
	Rounding      json.Number     `json:"rounding"`
	Total         json.Number     `json:"total"`
	TotalLocal    json.Number     `json:"totalLocal"`
	VatRows       []fixtureVatRow `json:"vatRows"`
	LineTotals    []json.Number   `json:"lineTotals"`
	NetUnitPrices []json.Number   `json:"netUnitPrices"`
	DiscountLines []struct {
		Name      string          `json:"name"`
		UnitPrice numeric.Decimal `json:"unitPrice"`
		VatRate   numeric.Decimal `json:"vatRate"`
	} `json:"discountLines"`
}

type ours struct {
	figures
	Reason string `json:"reason"`
}

type fixtureCase struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Input struct {
		IssuedOn                date.Date       `json:"issuedOn"`
		Lines                   []fixtureLine   `json:"lines"`
		Client                  string          `json:"client"`
		Supplier                string          `json:"supplier"`
		VatPriceMode            string          `json:"vatPriceMode"`
		RoundTotal              bool            `json:"roundTotal"`
		Currency                string          `json:"currency"`
		ExchangeRate            numeric.Decimal `json:"exchangeRate"`
		TransferredTaxLiability bool            `json:"transferredTaxLiability"`
		DocumentType            string          `json:"documentType"`
		DiscountPercent         numeric.Decimal `json:"discountPercent"`
	} `json:"input"`
	Observed figures `json:"observed"`
	Ours     *ours   `json:"ours"`
}

type fixture struct {
	Parties   map[string]fixtureParty `json:"parties"`
	Invoices  []fixtureCase           `json:"invoices"`
	Estimates []fixtureCase           `json:"estimates"`
	Expenses  []fixtureCase           `json:"expenses"`
	VatPayer  struct {
		Parties  map[string]fixtureParty `json:"parties"`
		Invoices []fixtureCase           `json:"invoices"`
		Expenses []fixtureCase           `json:"expenses"`
	} `json:"vatPayer"`
}

func ptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

var (
	nonPayer = models.PartySnapshot{Name: "Parita neplátce s.r.o.", Country: ptr("CZ"), VatMode: models.VatModeNonPayer}
	payer    = models.PartySnapshot{
		Name: "Parita plátce s.r.o.", Street: ptr("U Testa 1"), City: ptr("Praha"), Zip: ptr("132 00"), Country: ptr("CZ"),
		Identities: models.Identities{{Type: "cz-ico", Code: "87654326"}}, VatNo: ptr("CZ87654326"), VatPayer: true, VatMode: models.VatModeVatPayer,
	}
)

type labelled struct {
	kind     kind
	supplier models.PartySnapshot
	c        fixtureCase
}

func loadCases(t testing.TB) ([]labelled, map[string]fixtureParty) {
	t.Helper()
	data, err := os.ReadFile("testdata/document-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	parties := map[string]fixtureParty{}
	for k, v := range f.Parties {
		parties[k] = v
	}
	for k, v := range f.VatPayer.Parties {
		parties[k] = v
	}
	var all []labelled
	add := func(k kind, supplier models.PartySnapshot, list []fixtureCase) {
		for _, c := range list {
			all = append(all, labelled{k, supplier, c})
		}
	}
	add(invoiceKind, nonPayer, f.Invoices)
	add(estimateKind, nonPayer, f.Estimates)
	add(expenseKind, nonPayer, f.Expenses)
	add(invoiceKind, payer, f.VatPayer.Invoices)
	add(expenseKind, payer, f.VatPayer.Expenses)
	return all, parties
}

func partyOf(parties map[string]fixtureParty, key string) *models.PartySnapshot {
	if key == "" {
		return nil
	}
	p := parties[key]
	country := p.Country
	if country == "" {
		country = "CZ"
	}
	vatNo := p.OurVatNo
	if vatNo == "" {
		vatNo = p.VatNo
	}
	return &models.PartySnapshot{Name: p.Name, Country: ptr(country), VatNo: ptr(vatNo)}
}

func linesOf(c fixtureCase) []models.DocumentLine {
	lines := make([]models.DocumentLine, 0, len(c.Input.Lines))
	negative := false
	for _, l := range c.Input.Lines {
		lines = append(lines, models.DocumentLine{Name: l.Name, Quantity: l.Quantity, UnitName: l.UnitName, UnitPrice: l.UnitPrice, VatRate: l.VatRate})
		negative = negative || l.UnitPrice.Sign() < 0
	}
	if c.Input.DiscountPercent.IsZero() || len(c.Observed.DiscountLines) == 0 || negative {
		return lines
	}
	for _, d := range c.Observed.DiscountLines {
		name := d.Name
		if name == "" {
			name = "Sleva " + c.Input.DiscountPercent.String() + " %"
		}
		lines = append(lines, models.DocumentLine{Name: name, Quantity: numeric.FromInt(1), UnitPrice: d.UnitPrice, VatRate: d.VatRate})
	}
	return lines
}

func calculationOf(l labelled, parties map[string]fixtureParty) documents.Calculation {
	in := l.c.Input
	currency := in.Currency
	if currency == "" {
		currency = "CZK"
	}
	mode := models.VatPriceMode(in.VatPriceMode)
	if mode == "" {
		mode = models.VatPriceWithoutVat
	}
	c := documents.Calculation{
		IssuedOn: in.IssuedOn, Currency: currency, ExchangeRate: in.ExchangeRate, VatPriceMode: mode,
	}
	switch l.kind {
	case expenseKind:
		c.Regime = "CZ"
		supplier := partyOf(parties, in.Supplier)
		if supplier == nil {
			supplier = &models.PartySnapshot{Country: ptr("CZ")}
		}
		c.Supplier = *supplier
		c.Lines = documents.CleanLines(linesOf(l.c), true)
		c.ChargeVat = true
		c.SelfAssessed = in.TransferredTaxLiability
		if c.SelfAssessed {
			c.VatPriceMode = models.VatPriceWithoutVat
		}
	case estimateKind:
		client := in.Client
		if client == "" {
			client = "asseco"
		}
		c.Supplier, c.Client = l.supplier, partyOf(parties, client)
		c.Lines = documents.CleanLines(linesOf(l.c), true)
		c.ChargeVat = true
		c.RoundTotal = in.RoundTotal
	default:
		c.Supplier, c.Client = l.supplier, partyOf(parties, in.Client)
		c.Lines = documents.CleanLines(linesOf(l.c), l.supplier.VatPayer)
		c.ChargeVat = l.supplier.VatPayer
		c.ReverseCharge = in.TransferredTaxLiability
		c.RoundTotal = in.RoundTotal
		c.Type = models.DocumentType(in.DocumentType)
	}
	return c
}

func merged(c fixtureCase) (figures, string) {
	f := c.Observed
	if c.Ours == nil {
		return f, ""
	}
	o := c.Ours.figures
	accepted := false
	set := func(dst *json.Number, src json.Number) {
		if src != "" {
			*dst, accepted = src, true
		}
	}
	set(&f.Subtotal, o.Subtotal)
	set(&f.Rounding, o.Rounding)
	set(&f.Total, o.Total)
	set(&f.TotalLocal, o.TotalLocal)
	if o.VatRows != nil {
		f.VatRows, accepted = o.VatRows, true
	}
	if o.LineTotals != nil {
		f.LineTotals, accepted = o.LineTotals, true
	}
	if o.NetUnitPrices != nil {
		f.NetUnitPrices, accepted = o.NetUnitPrices, true
	}
	if !accepted {
		return f, ""
	}
	return f, c.Ours.Reason
}

func text(n json.Number) string { return numeric.MustParse(string(n)).String() }

func same(t *testing.T, what string, want json.Number, have numeric.Decimal) {
	t.Helper()
	if want != "" && !numeric.MustParse(string(want)).Equal(have) {
		t.Errorf("%s: want %s, have %s", what, want, have)
	}
}

func TestDocumentCases(t *testing.T) {
	ctx := languagestest.Context(t, languages.English)
	cases, parties := loadCases(t)
	if len(cases) == 0 {
		t.Fatal("no cases")
	}
	for _, l := range cases {
		t.Run(l.c.Key, func(t *testing.T) {
			calc := calculationOf(l, parties)
			want, accepted := merged(l.c)
			if *update {
				writeCase(ctx, t, l, calc, want, accepted)
				return
			}
			totals, err := documents.Calculate(ctx, calc)
			if err != nil {
				t.Fatal(err)
			}
			same(t, "subtotal", want.Subtotal, totals.Subtotal)
			if !calc.SelfAssessed {
				same(t, "rounding", want.Rounding, totals.Rounding)
			}
			same(t, "total", want.Total, totals.Total)
			same(t, "local total", want.TotalLocal, totals.TotalLocal)
			if want.VatRows != nil && len(want.VatRows) != len(totals.VatRows) {
				t.Fatalf("%d VAT rows, want %d", len(totals.VatRows), len(want.VatRows))
			}
			for i, r := range want.VatRows {
				have := totals.VatRows[i]
				same(t, fmt.Sprintf("rate %d", i), r.Rate, have.Rate)
				same(t, fmt.Sprintf("base %d", i), r.Base, have.Base)
				same(t, fmt.Sprintf("VAT %d", i), r.Vat, have.Vat)
				same(t, fmt.Sprintf("local VAT %d", i), r.VatLocal, have.VatLocal)
			}
			for i, s := range want.LineTotals {
				same(t, fmt.Sprintf("line sum %d", i+1), s, totals.LineSummaries[i].Base)
			}
			for i, p := range want.NetUnitPrices {
				same(t, fmt.Sprintf("net unit price %d", i+1), p, totals.LineSummaries[i].NetUnitPrice)
			}
			assertSameRequest(ctx, t, l.c.Key, calc)
			fromRequest, direct, err := documents.PreparedBothWays(ctx, calc)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(fromRequest, direct) {
				t.Errorf("the invoice prepared from the request differs from the one prepared directly:\n%s\n%s", fromRequest, direct)
			}
		})
	}
}

func assertSameRequest(ctx context.Context, t *testing.T, key string, calc documents.Calculation) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(taxCases, key+".json"))
	if err != nil {
		t.Fatalf("%v: run go test ./support/documents -run TestDocumentCases -update", err)
	}
	var stored struct {
		Request json.RawMessage `json:"request"`
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		t.Fatal(err)
	}
	req, err := documents.NewRequest(ctx, calc)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, stored.Request, mustJSON(t, req)) {
		t.Errorf("the GOBL request differs from %s.json in support/tax: rerun with -update", key)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return bytes.Equal(mustJSON(t, x), mustJSON(t, y))
}

type expectedRow struct {
	Percent     json.Number `json:"percent"`
	Base        string      `json:"base"`
	Amount      string      `json:"amount"`
	LocalAmount string      `json:"local_amount,omitempty"`
}

type expected struct {
	Total      string        `json:"total,omitempty"`
	Rounding   string        `json:"rounding,omitempty"`
	Payable    string        `json:"payable,omitempty"`
	TotalLocal string        `json:"total_local,omitempty"`
	VAT        []expectedRow `json:"vat,omitempty"`
	LineSums   []string      `json:"line_sums,omitempty"`
	LinePrices []string      `json:"line_prices,omitempty"`
}

func texts(list []json.Number) []string {
	out := make([]string, 0, len(list))
	for _, n := range list {
		out = append(out, text(n))
	}
	return out
}

func writeCase(ctx context.Context, t *testing.T, l labelled, calc documents.Calculation, f figures, accepted string) {
	t.Helper()
	req, err := documents.NewRequest(ctx, calc)
	if err != nil {
		t.Fatal(err)
	}
	e := expected{LineSums: texts(f.LineTotals), LinePrices: texts(f.NetUnitPrices)}
	if f.Subtotal != "" {
		e.Total = text(f.Subtotal)
	}
	if f.Rounding != "" && !calc.SelfAssessed {
		e.Rounding = text(f.Rounding)
	}
	if f.Total != "" {
		if calc.SelfAssessed {
			e.Total = text(f.Total)
		} else {
			e.Payable = text(f.Total)
		}
	}
	if f.TotalLocal != "" {
		e.TotalLocal = text(f.TotalLocal)
	}
	for _, r := range f.VatRows {
		row := expectedRow{Percent: r.Rate, Base: text(r.Base), Amount: text(r.Vat)}
		if r.VatLocal != "" {
			row.LocalAmount = text(r.VatLocal)
		}
		e.VAT = append(e.VAT, row)
	}
	file := struct {
		Title    string   `json:"title"`
		Accepted string   `json:"accepted,omitempty"`
		Request  any      `json:"request"`
		Expected expected `json:"expected"`
	}{Title: l.c.Title, Accepted: accepted, Request: req, Expected: e}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(file); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(taxCases, l.c.Key+".json"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkDocumentCases(b *testing.B) {
	ctx := languagestest.Context(b, languages.English)
	cases, parties := loadCases(b)
	calcs := make([]documents.Calculation, 0, len(cases))
	for _, l := range cases {
		calcs = append(calcs, calculationOf(l, parties))
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, c := range calcs {
			if _, err := documents.Calculate(ctx, c); err != nil {
				b.Fatal(err)
			}
		}
	}
}
