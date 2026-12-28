package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/models"
	"app/support/tax/countries/de/vatreport"
)

const bundesbankEndpoint = "https://api.statistiken.bundesbank.de/rest/data/BBEX3/*"

var bundesbankQuotes = map[string]string{
	"USD 2026-01": "1.1738", "USD 2026-02": "1.1824", "USD 2026-11": "1.1064", "CZK 2026-06": "24.208",
	"USD 2026-04-02": "1.25", "USD 2026-11-03": "1.25", "USD 2026-12-11": "1.2", "USD 2026-12-14": "1.25",
}

func bundesbankAnswer(req *httpclienttest.Request) httpclienttest.Answer {
	u, _ := url.Parse(req.URL)
	currency, period := strings.Split(u.Path, ".")[1], u.Query().Get("startPeriod")
	const columns = "BBK_STD_CURRENCY;TIME_PERIOD;OBS_VALUE\r\n"
	if quote := bundesbankQuotes[currency+" "+period]; quote != "" {
		return httpclienttest.Text(columns + currency + ";" + period + ";" + quote + "\r\n")
	}
	return httpclienttest.Text(columns)
}

func withBundesbank(client *laraveltest.Client) *httpclienttest.Fake {
	return httpclienttest.New(client).PreventStrayRequests().Respond(bundesbankEndpoint, httpclienttest.AnswerFunc(bundesbankAnswer))
}

func TestGermanMonthlyRateUsesSupplyMonthAndPreservesThePublishedQuote(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-24"))
	withBundesbank(client)
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Seller", "country": "DE", "vat_mode": "vat_payer", "vat_no": "DE123456788"}).AssertRedirect("/dashboard")
	buyer := addContact(t, client, map[string]any{"country": "DE", "name": "Buyer"})
	for _, tc := range []struct{ day, price string }{
		{"2026-01-31", "117380"},
		{"2026-02-01", "118240"},
		{"2026-11-30", "110640"},
	} {
		form := invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "taxable_fulfillment_due": tc.day, "currency": "USD", "lines": []any{line("Goods", "1", tc.price, "19")}})
		issued(t, client, form).AssertProp("invoice.subtotal_local", "100000.00").AssertProp("invoice.vat_total_local", "19000.00").AssertProp("invoice.total_local", "119000.00")
	}

	for _, tc := range []struct{ price, want string }{
		{"15.12", "0.62"}, {"15.13", "0.63"}, {"15.14", "0.63"}, {"302600015.13", "12500000.63"},
	} {
		form := invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "taxable_fulfillment_due": "2026-06-30", "currency": "CZK", "lines": []any{line("Goods", "1", tc.price, "19")}})
		issued(t, client, form).AssertProp("invoice.subtotal_local", tc.want)
	}
	const january = "0.8519338899301414"
	lookUpOnForm(client, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "USD", "rate_date": "2026-01-31"}).AssertProp("exchangeRate.rate", january)
	form := invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "currency": "USD", "lines": []any{line("Goods", "1", "117380", "19")}})
	submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", form).AssertRedirectBackWithErrors("exchange_rate")
	client.AssertDatabaseCount("invoices", 7)
	form["taxable_fulfillment_due"] = "2026-01-31"
	form["exchange_rate"] = january
	inv := issue(t, client, form)
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "exchange_rate": january})
	onInvoice(t, client, http.MethodPost, inv.ID, "/payments", map[string]any{"paid_on": "2026-12-03", "amount": "58690", "local_amount": "50000.00"})
	client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "remaining_local": "69000.00"})
	form["exchange_rate"] = "0.851934"
	issued(t, client, form).AssertProp("invoice.subtotal_local", "100000.01")
	delete(form, "exchange_rate")
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "0.9"}).AssertRedirect("/settings/exchange-rates")
	issued(t, client, form).AssertProp("invoice.subtotal_local", "105642.00")
}

func TestGermanMonthlyQuoteWaitsForPublication(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-01-31"))
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Seller", "country": "DE"}).AssertRedirect("/dashboard")
	fx := httpclienttest.New(client).PreventStrayRequests().Respond(bundesbankEndpoint, httpclienttest.NewSequence(
		httpclienttest.Text("BBK_STD_CURRENCY;TIME_PERIOD;OBS_VALUE\r\n"), httpclienttest.AnswerFunc(bundesbankAnswer)))
	query := map[string]any{"rate_currency": "USD", "rate_date": "2026-01-01"}
	lookUpOnForm(client, "/invoices/create", "exchangeRate", query).AssertProp("exchangeRate.rate", nil)
	fx.AssertNothingSent()
	client.TravelTo(day(t, "2026-02-01"))
	lookUpOnForm(client, "/invoices/create", "exchangeRate", query).AssertProp("exchangeRate.rate", nil)
	for range 2 {
		lookUpOnForm(client, "/invoices/create", "exchangeRate", query).AssertProp("exchangeRate.rate", "0.8519338899301414")
	}
	fx.AssertSentCount(2)
}

func TestBundesbankOutageBlocksOnlyDocumentsWithoutARate(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "DE")
	fx := httpclienttest.New(s.guest).PreventStrayRequests().Respond(bundesbankEndpoint, httpclienttest.Status(http.StatusServiceUnavailable))
	body := map[string]any{"currency": "USD", "issued_on": "2026-10-30", "lines": []any{line("Goods", "1", "100", "0")}}
	assertAPIError(s.api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, body)), http.StatusBadRequest, "EXCHANGE_RATE_UNAVAILABLE")
	s.web.AssertDatabaseCount("invoices", 0)
	fx.AssertSentCount(1)
	body["exchange_rate"] = "0.9"
	inv := s.create(t, body)
	s.web.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "exchange_rate": "0.9", "total_local": "90.00"})
	fx.AssertSentCount(1)
}

func TestGermanWorksheetFlagsReceiptsDuringABundesbankOutageAndRecovers(t *testing.T) {
	c, a := ownerClient(t)
	c.TravelTo(day(t, "2026-12-24"))
	buyer := germanCompany(t, c, a)
	if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	i := issue(t, c, invoiceForm(buyer.ID, map[string]any{"issued_on": "2026-01-15", "currency": "USD", "exchange_rate": "0.85", "lines": []any{line("Design", "1", "1173.80", "19")}}))
	onInvoice(t, c, http.MethodPost, i.ID, "/payments", map[string]any{"paid_on": "2026-01-20", "amount": "1396.82", "local_amount": "1190", "account_amount": "1190"}).AssertFlash("toast.code", "PAYMENT_RECORDED")
	fx := httpclienttest.New(c).PreventStrayRequests().Respond(bundesbankEndpoint, httpclienttest.NewSequence(httpclienttest.FailedConnection(), httpclienttest.AnswerFunc(bundesbankAnswer)))
	for n, want := range []struct {
		balance string
		issues  int
	}{{"0.00", 1}, {"190.00", 0}, {"190.00", 0}} {
		r, err := actions.GermanVAT(c.Context(), a.ID, 2026, 1, 1, true)
		if err != nil || r.Balance != want.balance || len(r.Issues) != want.issues || want.issues == 1 && r.Issues[0] != vatreport.ReviewRate {
			t.Fatalf("report %d: %+v %v", n+1, r, err)
		}
	}
	fx.AssertSentCount(2)
}

func TestExistingGermanDocumentsKeepTheirStoredMonthlyRateWithoutALookup(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "DE")
	fx := httpclienttest.New(s.guest).PreventStrayRequests().Respond(bundesbankEndpoint, httpclienttest.NewSequence(
		httpclienttest.AnswerFunc(bundesbankAnswer), httpclienttest.Status(http.StatusServiceUnavailable), httpclienttest.Status(http.StatusServiceUnavailable)))
	const january = "0.8519338899301414"
	const recorded = "0.8519338899301499"
	fields := map[string]any{"currency": "USD", "issued_on": "2026-01-15", "lines": []any{line("Goods", "1", "100", "0")}}
	inv := s.create(t, fields)
	fields["exchange_rate"] = january
	est := s.api.PostJSON(s.path("/estimates"), estimateForm(s.buyer.ID, fields)).AssertCreated().JSON[invoiceView]()
	exp := s.api.PostJSON(s.path("/expenses"), expenseForm(s.buyer.ID, fields)).AssertCreated().JSON[invoiceView]()
	fx.AssertSentCount(1)
	if err := cache.Flush(s.guest.Context()); err != nil {
		t.Fatal(err)
	}
	for _, doc := range []struct {
		table, path string
		id          int64
	}{{"invoices", "/invoices/", inv.ID}, {"estimates", "/estimates/", est.ID}, {"expenses", "/expenses/", exp.ID}} {
		if _, err := db.Table(doc.table).WhereEq("id", doc.id).Update(s.guest.Context(), db.Values{"exchange_rate": recorded}); err != nil {
			t.Fatal(err)
		}
		path := s.path(doc.path + itoa(doc.id))
		s.api.PatchJSON(path, map[string]any{"number": "KEPT-1"}).AssertOK()
		s.api.PatchJSON(path, map[string]any{"number": "KEPT-2", "exchange_rate": recorded}).AssertOK()
		s.web.AssertDatabaseHas(doc.table, db.Values{"id": doc.id, "exchange_rate": recorded, "number": "KEPT-2"})
	}
	path := s.on(inv.ID, "")
	s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": "2026-01-20"}).AssertOK()
	s.web.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "taxable_fulfillment_due": "2026-01-20", "exchange_rate": recorded})
	s.api.PatchJSON(s.path("/expenses/"+itoa(exp.ID)), map[string]any{"taxable_fulfillment_due": "2026-01-20", "exchange_rate": nil}).AssertOK()
	s.web.AssertDatabaseHas("expenses", db.Values{"id": exp.ID, "taxable_fulfillment_due": "2026-01-20", "exchange_rate": recorded})
	fx.AssertSentCount(1)
	assertAPIError(s.api.PatchJSON(path, map[string]any{"exchange_rate": january}), http.StatusBadRequest, "EXCHANGE_RATE_UNAVAILABLE")
	assertAPIError(s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": "2026-02-15", "exchange_rate": recorded}), http.StatusBadRequest, "EXCHANGE_RATE_UNAVAILABLE")
	s.web.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "exchange_rate": recorded, "number": "KEPT-2"})
	submit(t, s.web, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "0.9"}).AssertRedirect("/settings/exchange-rates")
	s.api.PatchJSON(path, map[string]any{"taxable_fulfillment_due": "2026-01-21"}).AssertOK()
	s.web.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "exchange_rate": "0.9"})
}
