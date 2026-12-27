package feature_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	gobleet "github.com/invopop/gobl.cz.eet"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"
	"go.laravel.com/workflow"

	"app/database/factories"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/services"
	"app/support/caeet"
	"app/support/eet"
	eetcert "app/support/eet/eettest"
	"app/tests"
	"app/tests/eettest"
	"app/workflows"
)

type eetSetup struct {
	client  *laraveltest.Client
	account models.Account
	eet     *eettest.Fake
	queued  *queuetest.Fake
	sent    int
}

func eetOwner(t *testing.T, with ...laraveltest.Option) *eetSetup {
	t.Helper()
	client, account := ownerClient(t, with...)
	client.TravelTo(day(t, "2026-12-10"))
	fake := &eettest.Fake{}
	services.From(client.Context()).Eet = fake
	client.PasswordConfirmed()
	return &eetSetup{client: client, account: account, eet: fake, queued: queuetest.New(client, queuetest.Only(listeners.SendEetSale{}))}
}

func eetFields(overrides map[string]string) url.Values {
	fields := url.Values{
		"_method": {"PUT"}, "certificate_password": {"heslo"}, "eic": {"CZ25596641"}, "unit_number": {"303"},
		"cash_register": {"Kasa1"}, "invoice_default": {"1"}, "playground": {"1"},
	}
	for k, v := range overrides {
		fields.Set(k, v)
	}
	return fields
}

func saveEet(client *laraveltest.Client, overrides map[string]string) *webtest.Response {
	return client.From("/settings/eet/edit").Upload("/settings/eet", eetFields(overrides),
		webtest.File{Field: "certificate_file", Name: "CA_EET.p12", Content: []byte("pkcs12 bytes")})
}

func setUpEet(t *testing.T, s *eetSetup) {
	t.Helper()
	saveEet(s.client, nil).AssertRedirect("/settings/eet").AssertFlash("toast.code", "EET_SAVED")
}

func eetSaleOf(t *testing.T, client *laraveltest.Client, invoiceID int64, kind models.EetSaleKind) models.EetSale {
	t.Helper()
	sale, err := model.Query[models.EetSale]().WhereEq("invoice_id", invoiceID).WhereEq("kind", kind).First(client.Context())
	if err != nil {
		t.Fatalf("eet %s of invoice %d: %v", kind, invoiceID, err)
	}
	return sale
}

func sendQueued(t *testing.T, s *eetSetup) {
	t.Helper()
	pushed := s.queued.Pushed[listeners.SendEetSale]()
	for _, job := range pushed[s.sent:] {
		s.client.Attempt(job.Job).AssertSucceeded()
	}
	s.sent = len(pushed)
}

func eetInvoice(t *testing.T, s *eetSetup, overrides map[string]any) invoiceView {
	t.Helper()
	return issue(t, s.client, invoiceForm(asseco(t, s.client).ID, overrides))
}

func TestProductionAlwaysRecordsInEetAndOffersNoTestEnvironment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "MCP_ENABLED": "false", "APP_URL": "http://example.com"}))
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	client.TravelTo(day(t, "2026-12-10"))
	fake := &eettest.Fake{}
	services.From(client.Context()).Eet = fake
	client.PasswordConfirmed()

	client.Get("/settings/eet/edit").AssertOK().AssertProp("settings.playground_available", false).AssertProp("settings.playground", false)
	saveEet(client, map[string]string{"playground": "1"}).AssertRedirect("/settings/eet")

	client.AssertDatabaseHas("eet_settings", db.Values{"account_id": account.ID, "playground": false})
	if sent := fake.Sent(); len(sent) != 1 || !sent[0].Production {
		t.Fatalf("verified outside production %+v", sent)
	}
}

func TestEetSetupIsTheOwnersBehindTheConfirmedPassword(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-10"))
	fake := &eettest.Fake{}
	services.From(client.Context()).Eet = fake

	accountant := joined(client, account, models.RoleAccountant)
	assertErrorPage(accountant.Get("/settings/eet"), http.StatusForbidden)
	assertErrorPage(saveEet(accountant, nil), http.StatusForbidden)
	client.AssertDatabaseMissing("eet_settings", db.Values{"account_id": account.ID})

	client.Get("/settings/eet").AssertOK().AssertInertia("EetSettings/Show").
		AssertProp("settings.configured", false).AssertProp("settings.playground", true)
	saveEet(client, nil).AssertRedirect("/settings/user/confirm-password")
	client.AssertDatabaseMissing("eet_settings", db.Values{"account_id": account.ID})

	client.PasswordConfirmed()
	saveEet(client, nil).AssertRedirect("/settings/eet").AssertFlash("toast.code", "EET_SAVED")
	client.Get("/settings/eet").AssertProp("settings.configured", true).AssertProp("settings.eic", "CZ25596641").
		AssertProp("settings.unit_number", "303").AssertProp("settings.cash_register", "Kasa1").
		AssertProp("settings.invoice_default", true).AssertProp("settings.certificate_subject", "CN=Fake EET")
	sent := fake.Sent()
	if len(sent) != 1 || !sent[0].Verify || sent[0].Production || string(sent[0].Certificate) != "pkcs12 bytes" || sent[0].Password != "heslo" {
		t.Fatalf("verification messages %+v", sent)
	}
	stored, err := db.Table("eet_settings").WhereEq("account_id", account.ID).Value[string](client.Context(), "certificate")
	if err != nil || strings.Contains(stored, "pkcs12") {
		t.Fatalf("certificate stored as %q (%v)", stored, err)
	}

	saveEet(client, map[string]string{"cash_register": "Kasa 2", "playground": "0"}).AssertRedirect("/settings/eet")
	client.AssertDatabaseHas("eet_settings", db.Values{"account_id": account.ID, "cash_register": "Kasa 2", "playground": false})
	if sent := fake.Sent(); !sent[len(sent)-1].Production {
		t.Fatal("the switched off test environment still verified in the Playground")
	}
	submit(t, client, http.MethodDelete, "/settings/eet", nil).AssertRedirect("/settings/eet").AssertFlash("toast.code", "EET_DISABLED")
	client.AssertDatabaseMissing("eet_settings", db.Values{"account_id": account.ID})
}

func TestARefusedVerificationKeepsEetOff(t *testing.T) {
	s := eetOwner(t)
	s.eet.Errors = []error{fmt.Errorf("%w: validation: 6: unit", eet.ErrRefused)}

	res := saveEet(s.client, nil).AssertRedirect("/settings/eet/edit")
	assertFlashedError(res, "EET_VERIFICATION_REFUSED")
	s.client.AssertDatabaseMissing("eet_settings", db.Values{"account_id": s.account.ID})

	saveEet(s.client, map[string]string{"cash_register": "Kasa*1", "unit_number": "0"}).AssertRedirectBackWithErrors("cash_register", "unit_number")
	s.client.From("/settings/eet/edit").Upload("/settings/eet", eetFields(nil)).AssertRedirectBackWithErrors("certificate_file")
	s.client.AssertDatabaseMissing("eet_settings", db.Values{"account_id": s.account.ID})
}

func TestAnEicOtherThanTheCertificatesOnlyWarns(t *testing.T) {
	s := eetOwner(t)
	s.eet.Certificate = eet.Certificate{TaxID: "CZ11111111", Subject: "CN=CZ11111111", ExpiresAt: day(t, "2029-01-01")}

	saveEet(s.client, nil).AssertRedirect("/settings/eet").
		AssertFlash("toast.code", "EET_SAVED_EIC_DIFFERS").AssertFlash("toast.params.eic", "CZ11111111")
	s.client.AssertDatabaseHas("eet_settings", db.Values{"account_id": s.account.ID, "eic": "CZ25596641"})
}

func TestInvoiceNumbersEetCannotTakeStopTheSetup(t *testing.T) {
	s := eetOwner(t)
	submit(t, s.client, http.MethodPost, "/settings/number-series", map[string]any{"type": "invoice", "format": "FAKTURA-ZA-SLUZBY-#yyyy#-#dddd#"}).
		AssertRedirect("/settings/number-series")

	assertFlashedError(saveEet(s.client, nil), "EET_NUMBER_FORMAT")
	s.client.AssertDatabaseMissing("eet_settings", db.Values{"account_id": s.account.ID})
}

func TestASavedInvoiceIsRecordedInEet(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	s.client.Get("/invoices/create").AssertProp("values.fiscalization", true).AssertProp("documentDefaults.fiscalization", true)

	inv := eetInvoice(t, s, map[string]any{"issued_on": "2026-12-01"})
	sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	if sale.Status != models.EetPending || sale.Number != *inv.Number || sale.Total.String() != "308.64" || !sale.SoldAt.Equal(s.client.Now()) ||
		sale.Environment != models.EetPlayground || sale.CashRegister != "Kasa1" {
		t.Fatalf("sale %+v", sale)
	}
	s.queued.AssertPushedTimes[listeners.SendEetSale](1)
	sendQueued(t, s)

	sale = eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	if sale.Status != models.EetRecorded || sale.Pok == nil || !strings.HasSuffix(*sale.Pok, "-ff") || sale.Attempts != 1 {
		t.Fatalf("sale after sending %+v", sale)
	}
	invoicePage(s.client, inv.ID).AssertProp("invoice.fiscalization", true).AssertProp("invoice.eet_sale.status", "recorded").
		AssertProp("invoice.eet_sale.pok", *sale.Pok)
	invoiceList(s.client, "").AssertProp("invoices.data.0.eet_sale.status", "recorded")
	s.client.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": "eet_sale_recorded", "detail": *sale.Pok})
	s.client.Get("/settings/eet").AssertProp("sales.0.number", *inv.Number)
	s.client.Get("/bank/eet-sales").AssertOK().AssertInertia("Bank/EetSales").AssertProp("sales.data.0.status", "recorded")

	sent := s.eet.Sent()
	last := sent[len(sent)-1]
	if last.Verify || last.Resend || last.Production {
		t.Fatalf("sale message %+v", last)
	}
}

type refusingEet struct{ *eettest.Fake }

func (f refusingEet) Send(ctx context.Context, m eet.Message) (eet.Reply, error) {
	reply, err := f.Fake.Send(ctx, m)
	if err != nil {
		return reply, err
	}
	reply.POK = ""
	reply.TransactionID = "transaction-75"
	reply.Rejection = &gobleet.ResponseError{Code: 6, Message: "unit refused"}
	reply.Warnings = []eet.Warning{{Code: 1, Message: "check unit"}}
	return reply, fmt.Errorf("%w: %w", eet.ErrRefused, reply.Rejection.Err())
}

func TestEetRejectionDetailsSurviveACorrection(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	ctx := s.client.Context()
	services.From(ctx).Eet = refusingEet{s.eet}
	inv := eetInvoice(t, s, nil)
	sendQueued(t, s)
	services.From(ctx).Eet = s.eet
	submit(t, s.client, http.MethodPut, "/invoices/"+itoa(inv.ID), map[string]any{
		"issued_on": "2026-11-02", "lines": []any{line("Service", "1", "200", "0")},
	}).AssertRedirect("/invoices/" + itoa(inv.ID))
	sendQueued(t, s)
	s.client.AssertDatabaseCount("eet_sale_attempts", 2)
	s.client.AssertDatabaseHas("eet_sales", db.Values{"invoice_id": inv.ID, "status": models.EetRecorded, "total": "200.00"})
	ids, err := db.Select[int64](ctx, `select invoice_id from eet_sale_attempts where account_id = ? and status = ?
		and transaction_id = ? and error_code = ? and request->'header'->>'UUID' = reply->'header'->>'UUID'
		and reply->'rejection'->>'Message' = 'unit refused' and reply->'warnings'->0->>'code' = '1'`,
		s.account.ID, models.EetRejected, "transaction-75", "6")
	if err != nil || len(ids) != 1 || ids[0] != inv.ID {
		t.Fatalf("rejected message for invoice %d: %v, %v", inv.ID, ids, err)
	}
}

func TestEetAttemptsRemainImmutableUntilTheAccountCloses(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	s.client.AssertDatabaseCount("eet_sale_attempts", 0)
	inv := eetInvoice(t, s, nil)
	sendQueued(t, s)
	ctx := s.client.Context()
	attempts, err := db.Select[string](ctx, `select row_to_json(a)::text from eet_sale_attempts a
		where account_id = ? and invoice_id = ? and request->'header'->>'UUID' = reply->'header'->>'UUID'
		and request->'data'->>'Total' = '308.64' and reply->>'pok' is not null`, s.account.ID, inv.ID)
	if err != nil || len(attempts) != 1 {
		t.Fatalf("expected one matching request and confirmation: %v", err)
	}
	for _, secret := range []string{"heslo", "pkcs12 bytes", "SignatureValue", "X509Certificate"} {
		if strings.Contains(attempts[0], secret) {
			t.Fatal("credentials or signature in attempt")
		}
	}
	for _, query := range []string{"update eet_sale_attempts set status = 'pending' where account_id = ?", "delete from eet_sale_attempts where account_id = ?"} {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx, query, s.account.ID)
			return err
		})
		if err == nil || !strings.Contains(err.Error(), "EET sale attempts are immutable") {
			t.Fatalf("expected immutable attempt: %v", err)
		}
	}
	s.client.Delete("/settings/current-account").AssertRedirect("/login").AssertGuest()
	s.client.AssertDatabaseCount("eet_sale_attempts", 0)
}

func TestAForeignInvoiceRecordsItsTotalInCrowns(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	submit(t, s.client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "25.125"}).AssertRedirect("/settings/exchange-rates")

	inv := eetInvoice(t, s, map[string]any{"currency": "EUR", "lines": []any{line("Service", "1", "99.99", "0")}})
	sendQueued(t, s)

	sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	invoicePage(s.client, inv.ID).AssertProp("invoice.total_local", sale.Total.String())
	if sale.Status != models.EetRecorded || sale.Total.String() != "2512.25" {
		t.Fatalf("sale %+v", sale)
	}
	sent := s.eet.Sent()
	client, err := gobleet.New()
	if err != nil {
		t.Fatal(err)
	}
	message, err := client.NewSale(sent[len(sent)-1].Envelope)
	if err != nil || message.Data.Total != "2512.25" || message.Data.Number != *inv.Number || message.Data.SoldAt != "2026-12-10T13:00:00+01:00" {
		t.Fatalf("message %+v, %v", message, err)
	}
}

func TestOnlyIssuedNonZeroInvoicesWithTheSwitchAreRecorded(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	buyer := asseco(t, s.client)

	for _, form := range []map[string]any{
		invoiceForm(buyer.ID, map[string]any{"fiscalization": false}),
		invoiceForm(buyer.ID, map[string]any{"document_type": "proforma"}),
		invoiceForm(buyer.ID, map[string]any{"lines": []any{line("Zdarma", "1", "0", "21")}}),
	} {
		inv := issue(t, s.client, form)
		s.client.AssertDatabaseMissing("eet_sales", db.Values{"invoice_id": inv.ID})
	}
	draft := submit(t, s.client, http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{"draft": true})).Prop[invoiceView]("invoice")
	s.client.AssertDatabaseMissing("eet_sales", db.Values{"invoice_id": draft.ID})

	submit(t, s.client, http.MethodPut, "/invoices/"+itoa(draft.ID), invoiceForm(buyer.ID, map[string]any{"draft": false})).
		AssertRedirect("/invoices/" + itoa(draft.ID))
	if sale := eetSaleOf(t, s.client, draft.ID, models.EetSaleKindSale); sale.Status != models.EetPending {
		t.Fatalf("issued draft %+v", sale)
	}
}

func TestUnconfirmedSalesAreSentAgainByTheHourlySweep(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	s.eet.Errors = []error{fmt.Errorf("%w: connection: timeout", eet.ErrUnavailable)}

	inv := eetInvoice(t, s, nil)
	sendQueued(t, s)
	sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	if sale.Status != models.EetPending || sale.Attempts != 1 || sale.Error == nil {
		t.Fatalf("sale after a timeout %+v", sale)
	}

	s.client.Travel(time.Hour)
	s.client.Command("eet:send-sales").AssertSuccessful()
	sale = eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	sent := s.eet.Sent()
	if sale.Status != models.EetRecorded || sale.Attempts != 2 || sale.Error != nil || !sent[len(sent)-1].Resend {
		t.Fatalf("sale after the sweep %+v", sale)
	}
	s.client.AssertDatabaseCount("eet_sale_attempts", 2)
	s.client.AssertDatabaseHas("eet_sale_attempts", db.Values{"eet_sale_id": sale.ID, "status": models.EetPending, "error_code": "unavailable", "resend": false, "reply": nil})
	s.client.AssertDatabaseHas("eet_sale_attempts", db.Values{"eet_sale_id": sale.ID, "status": models.EetRecorded, "resend": true})
	if !sale.SoldAt.Equal(day(t, "2026-12-10")) {
		t.Fatalf("sold at %s, want the save", sale.SoldAt)
	}
}

func TestAnUnusableCertificateLeavesTheSaleWaiting(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	s.eet.Errors = []error{fmt.Errorf("%w: it expired on 2026-12-01", eet.ErrCertificate)}

	inv := eetInvoice(t, s, nil)
	sendQueued(t, s)

	invoicePage(s.client, inv.ID).AssertProp("invoice.eet_sale.status", "waiting_for_certificate")
	s.client.Command("eet:send-sales").AssertSuccessful()
	if sent := s.eet.Sent(); sent[len(sent)-1].Resend {
		t.Fatal("the first signed request after certificate recovery was marked as a resend")
	}
	invoicePage(s.client, inv.ID).AssertProp("invoice.eet_sale.status", "recorded")
}

func TestARejectedSaleRaisesATodoAndIsSentAgainAfterAFix(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	s.eet.Errors = []error{fmt.Errorf("%w: validation: 3: schema", eet.ErrRefused)}

	inv := eetInvoice(t, s, nil)
	sendQueued(t, s)

	sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	if sale.Status != models.EetRejected {
		t.Fatalf("sale %+v", sale)
	}
	s.client.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": "eet_sale_rejected"})
	s.client.AssertDatabaseHas("todos", db.Values{"account_id": s.account.ID, "kind": "eet_sale_rejected", "invoice_id": inv.ID, "resolved_at": nil})

	s.client.Travel(time.Minute)
	submit(t, s.client, http.MethodPut, "/invoices/"+itoa(inv.ID), map[string]any{"issued_on": "2026-11-02", "lines": []any{line("Vývoj", "3", "100", "21")}}).
		AssertRedirect("/invoices/" + itoa(inv.ID))
	sale = eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	if sale.Status != models.EetPending || sale.Total.String() != "300.00" || sale.Attempts != 0 {
		t.Fatalf("sale after the fix %+v", sale)
	}
	s.client.AssertDatabaseMissing("todos", db.Values{"kind": "eet_sale_rejected", "resolved_at": nil})
	sendQueued(t, s)
	invoicePage(s.client, inv.ID).AssertProp("invoice.eet_sale.status", "recorded")
}

func TestARecordedInvoiceKeepsItsFiguresAndStays(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	inv := eetInvoice(t, s, nil)
	sendQueued(t, s)

	res := submit(t, s.client.From("/invoices/"+itoa(inv.ID)+"/edit"), http.MethodPut, "/invoices/"+itoa(inv.ID),
		map[string]any{"issued_on": "2026-11-02", "lines": []any{line("Vývoj", "3", "100", "21")}})
	assertFlashedError(res, "EET_SALE_RECORDED")
	assertFlashedError(submit(t, s.client.From("/invoices/"+itoa(inv.ID)), http.MethodDelete, "/invoices/"+itoa(inv.ID), nil), "EET_SALE_RECORDED")
	invoicePage(s.client, inv.ID).AssertProp("invoice.total", inv.Total).AssertProp("invoice.deleted_at", nil)

	submit(t, s.client, http.MethodPut, "/invoices/"+itoa(inv.ID), map[string]any{"issued_on": "2026-11-02", "note": "Děkujeme",
		"lines": []any{line("Vývoj", "2.5", "123.456", "21")}}).AssertRedirect("/invoices/" + itoa(inv.ID))
	invoicePage(s.client, inv.ID).AssertProp("invoice.note", "Děkujeme")
}

func TestANonPayersCancellationRecordsTheSaleNegative(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	inv := eetInvoice(t, s, nil)

	onInvoice(t, s.client, http.MethodPost, inv.ID, "/cancellation", nil)
	storno := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindStorno)
	if storno.Total.String() != "-308.64" || storno.Status != models.EetPending {
		t.Fatalf("storno %+v", storno)
	}
	s.client.Attempt(listeners.SendEetSale{SaleID: storno.ID}).AssertSucceeded()
	if got := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindStorno); got.Status != models.EetPending || got.Attempts != 0 {
		t.Fatalf("storno sent before the sale %+v", got)
	}

	sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	s.client.Attempt(listeners.SendEetSale{SaleID: sale.ID}).AssertSucceeded()
	sendQueued(t, s)

	if got := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindStorno); got.Status != models.EetRecorded || got.Pok == nil {
		t.Fatalf("storno %+v", got)
	}
	s.client.AssertDatabaseCount("eet_sale_attempts", 2)
	s.client.AssertDatabaseHas("eet_sale_attempts", db.Values{"eet_sale_id": storno.ID, "kind": models.EetSaleKindStorno, "total": "-308.64", "status": models.EetRecorded})
	invoicePage(s.client, inv.ID).AssertProp("invoice.eet_sale.status", "cancelled")
	s.client.AssertDatabaseHas("events", db.Values{"invoice_id": inv.ID, "name": "eet_sale_cancelled"})
	assertFlashedError(submit(t, s.client.From("/invoices/"+itoa(inv.ID)), http.MethodDelete, "/invoices/"+itoa(inv.ID)+"/cancellation", nil), "EET_SALE_RECORDED")
}

func TestANumberEetCannotTakeIsNotRecorded(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)

	inv := eetInvoice(t, s, map[string]any{"number": "FAKTURA-ŽLUŤOUČKÁ-2026-000001"})

	sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	if sale.Status != models.EetRejected || sale.Error == nil || !strings.Contains(*sale.Error, "does not fit EET") {
		t.Fatalf("sale %+v", sale)
	}
	s.queued.AssertNotPushed[listeners.SendEetSale]()
}

func TestTemplatesCarryTheEetSwitchToTheirInvoices(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	buyer := asseco(t, s.client)
	s.client.Get("/generators/create").AssertProp("values.fiscalization", true)

	with := saveGenerator(t, s.client, generatorForm(buyer.ID, map[string]any{"fiscalization": true}))
	without := saveGenerator(t, s.client, generatorForm(buyer.ID, map[string]any{"name": "Bez EET", "fiscalization": false}))
	s.client.Get("/generators/"+itoa(with.ID)+"/edit").AssertProp("values.fiscalization", true)

	for generator, recorded := range map[int64]bool{with.ID: true, without.ID: false} {
		res := submit(t, s.client, http.MethodPost, "/generators/"+itoa(generator)+"/invoices", nil)
		inv := res.Prop[invoiceView]("invoice")
		res.AssertProp("invoice.fiscalization", recorded)
		exists, err := model.Query[models.EetSale]().WhereEq("invoice_id", inv.ID).Exists(s.client.Context())
		if err != nil || exists != recorded {
			t.Fatalf("invoice of generator %d recorded %v, want %v (%v)", generator, exists, recorded, err)
		}
	}
}

func TestSalesWaitWhileEetIsSwitchedOff(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	inv := eetInvoice(t, s, nil)
	submit(t, s.client, http.MethodDelete, "/settings/eet", nil).AssertRedirect("/settings/eet")

	sendQueued(t, s)
	s.client.Command("eet:send-sales").AssertSuccessful()

	sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	if sale.Status != models.EetPending || sale.Attempts != 0 {
		t.Fatalf("sale %+v", sale)
	}
	s.client.Get("/invoices/create").AssertProp("values.fiscalization", false).AssertProp("documentDefaults.fiscalization", false)
}

func TestSalesLeftUnsentAMonthAfterEetIsSwitchedOffAreDropped(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	inv := eetInvoice(t, s, nil)
	s.eet.Errors = []error{eet.ErrUnavailable}
	sendQueued(t, s)
	submit(t, s.client, http.MethodDelete, "/settings/eet", nil).AssertRedirect("/settings/eet")

	s.client.Travel(29 * 24 * time.Hour)
	s.client.Command("eet:send-sales").AssertSuccessful()
	eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)

	s.client.Travel(3 * 24 * time.Hour)
	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.AssertDatabaseMissing("eet_sales", db.Values{"invoice_id": inv.ID})
	s.client.AssertDatabaseHas("eet_sale_attempts", db.Values{"invoice_id": inv.ID, "status": models.EetPending})
}

func eetCertificateExpiresIn(t *testing.T, s *eetSetup, days int) {
	t.Helper()
	if _, err := db.Table("eet_settings").WhereEq("account_id", s.account.ID).
		Update(s.client.Context(), db.Values{"certificate_expires_at": s.client.Now().AddDate(0, 0, days)}); err != nil {
		t.Fatal(err)
	}
}

func eetSettingsOf(t *testing.T, s *eetSetup) models.EetSettings {
	t.Helper()
	settings, err := model.Query[models.EetSettings]().WhereEq("account_id", s.account.ID).First(s.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return settings
}

const caRequests = caeet.ProductionURL + "/request/"

func setUpRenewableEet(t *testing.T, s *eetSetup) {
	t.Helper()
	_, p12 := eetcert.Certificate(t, "CZ25596641", s.client.Now().AddDate(0, 0, 29))
	s.client.From("/settings/eet/edit").Upload("/settings/eet",
		eetFields(map[string]string{"certificate_password": eetcert.Password, "playground": "0"}),
		webtest.File{Field: "certificate_file", Name: "CA_EET.p12", Content: p12}).
		AssertRedirect("/settings/eet").AssertFlash("toast.code", "EET_SAVED")
}

func renewingCA(t *testing.T, s *eetSetup, ca *httpclienttest.Fake) *httpclienttest.Fake {
	t.Helper()
	setUpRenewableEet(t, s)
	return ca.PreventStrayRequests().
		Respond(caRequests+"not-finished", httpclienttest.Text(`{"data":[]}`)).
		Respond(caRequests+"renew", httpclienttest.Text(`{"reqId":"request-1"}`).WithStatus(http.StatusCreated)).
		Respond(caRequests+"*/ack-download", httpclienttest.Status(http.StatusNoContent)).
		Respond("*", httpclienttest.Status(http.StatusNotFound))
}

func renewedCertificate(t *testing.T) ([]byte, httpclienttest.Answer) {
	t.Helper()
	_, p12 := eetcert.Certificate(t, "CZ25596641", day(t, "2030-01-01"))
	return p12, httpclienttest.JSON(map[string]any{"pkcs12": p12, "password": eetcert.Password})
}

func assertCACalls(t *testing.T, ca *httpclienttest.Fake, want ...string) {
	t.Helper()
	var got []string
	for _, req := range ca.Sent() {
		got = append(got, req.Method+" "+strings.TrimPrefix(req.URL, caRequests))
	}
	if !slices.Equal(got, want) {
		t.Fatalf("CA calls %q, want %q", got, want)
	}
}

func TestAPlaygroundCertificateIsNotRenewed(t *testing.T) {
	s := eetOwner(t)
	ca := renewingCA(t, s, httpclienttest.New(s.client))
	if _, err := model.Query[models.EetSettings]().WhereEq("account_id", s.account.ID).Update(s.client.Context(), db.Values{"playground": true}); err != nil {
		t.Fatal(err)
	}
	eetCertificateExpiresIn(t, s, 10)

	s.client.Command("eet:send-sales").AssertSuccessful()

	ca.AssertNothingSent()
}

func TestTheCertificateIsRenewedAMonthBeforeItExpires(t *testing.T) {
	s := eetOwner(t, laraveltest.Env(map[string]string{"WORKFLOW_STORE": "database", "QUEUE_CONNECTION": "database"}))
	renewed, claim := renewedCertificate(t)
	ca := renewingCA(t, s, httpclienttest.New(s.client).
		Respond(caRequests+"request-1/status", httpclienttest.NewSequence(
			httpclienttest.Text(`{"state":"INPROCESS","pollAfterSeconds":120}`),
			httpclienttest.Text(`{"state":"ISSUED"}`),
		)).
		Respond(caRequests+"request-1/claim-download", claim))

	eetCertificateExpiresIn(t, s, 30)
	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.AssertDatabaseCount("workflow_runs", 0)
	ca.AssertNothingSent()

	eetCertificateExpiresIn(t, s, 29)
	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.AssertDatabaseCount("workflow_runs", 1).AssertDatabaseCount("jobs", 1)
	ca.AssertNothingSent()
	s.client.Command("queue:work --stop-when-empty").AssertSuccessful()
	ca.AssertSentCount(3)
	if settings := eetSettingsOf(t, s); settings.RenewalRequestID == nil || *settings.RenewalRequestID != "request-1" {
		t.Fatalf("settings %+v", settings)
	}

	s.client.Travel(119 * time.Second)
	s.client.Command("queue:work --stop-when-empty").AssertSuccessful()
	ca.AssertSentCount(3)
	s.client.Travel(time.Second)
	s.client.Command("queue:work --stop-when-empty").AssertSuccessful()
	ca.AssertSentCount(6)
	settings := eetSettingsOf(t, s)
	if !bytes.Equal(settings.Certificate.Value, renewed) || settings.CertificatePassword.Value != eetcert.Password ||
		settings.CertificateExpiresAt.Year() != 2030 || settings.RenewalRequestID != nil || settings.RenewalAckID != nil {
		t.Fatalf("settings after renewal %+v", settings)
	}
	s.client.AssertDatabaseHas("events", db.Values{"account_id": s.account.ID, "name": "eet_certificate_renewed"})
}

func TestARenewalStartedEarlierIsPickedUp(t *testing.T) {
	s := eetOwner(t)
	ca := renewingCA(t, s, httpclienttest.New(s.client).
		Respond(caRequests+"not-finished", httpclienttest.Text(`{"data":["open-7"]}`)).
		Respond(caRequests+"open-7/status", httpclienttest.Text(`{"state":"INPROCESS","pollAfterSeconds":60}`)))
	eetCertificateExpiresIn(t, s, 10)

	s.client.Command("eet:send-sales").AssertSuccessful()

	assertCACalls(t, ca, "GET not-finished", "GET open-7/status")
}

func TestAnEetWorkflowResumesAStoredRequestAndItsPollDeadline(t *testing.T) {
	s := eetOwner(t)
	_, claim := renewedCertificate(t)
	ca := renewingCA(t, s, httpclienttest.New(s.client).
		Respond(caRequests+"legacy-request/status", httpclienttest.Text(`{"state":"ISSUED"}`)).
		Respond(caRequests+"legacy-request/claim-download", claim))
	eetCertificateExpiresIn(t, s, 60)
	settings := eetSettingsOf(t, s)
	if err := model.Update(s.client.Context(), &settings, db.Values{
		"renewal_request_id": "legacy-request", "renewal_poll_at": s.client.Now().Add(time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.Travel(59 * time.Second)
	s.client.Command("workflow:recover").AssertSuccessful()
	ca.AssertNothingSent()
	s.client.Travel(time.Second)
	s.client.Command("workflow:recover").AssertSuccessful()
	assertCACalls(t, ca, "GET legacy-request/status", "POST legacy-request/claim-download", "POST legacy-request/ack-download")
}

func TestALostEetRenewResponseReusesTheCARequest(t *testing.T) {
	s := eetOwner(t)
	ca := renewingCA(t, s, httpclienttest.New(s.client).
		Respond(caRequests+"not-finished", httpclienttest.NewSequence(
			httpclienttest.Text(`{"data":[]}`),
			httpclienttest.Text(`{"data":["accepted-request"]}`),
		)).
		Respond(caRequests+"renew", httpclienttest.FailedConnection()).
		Respond(caRequests+"accepted-request/status", httpclienttest.Text(`{"state":"INPROCESS","pollAfterSeconds":60}`)))
	eetCertificateExpiresIn(t, s, 29)

	s.client.Command("eet:send-sales").AssertSuccessful()
	if got := eetSettingsOf(t, s); got.RenewalRequestID != nil {
		t.Fatal("an unconfirmed request was stored")
	}
	s.client.Travel(time.Minute)
	s.client.Command("workflow:recover").AssertSuccessful()
	assertCACalls(t, ca, "GET not-finished", "POST renew", "GET not-finished", "GET accepted-request/status")
	s.client.AssertDatabaseHas("eet_settings", db.Values{"account_id": s.account.ID, "renewal_request_id": "accepted-request"})
}

func TestAnEetWorkflowCannotUseAnotherCompanysSettings(t *testing.T) {
	s := eetOwner(t)
	ca := renewingCA(t, s, httpclienttest.New(s.client))
	eetCertificateExpiresIn(t, s, 10)
	_, other := strangerWithAccount(s.client.NewBrowser())
	settings := eetSettingsOf(t, s)

	id, err := workflow.Start(s.client.Context(), workflows.RenewEetCertificate{AccountID: other.ID, SettingsID: settings.ID})
	if err != nil {
		t.Fatal(err)
	}
	if run, _, err := workflow.Find(s.client.Context(), id); err != nil || run.Status != workflow.Completed {
		t.Fatalf("workflow status %s: %v", run.Status, err)
	}
	ca.AssertNothingSent()
	s.client.AssertDatabaseHas("eet_settings", db.Values{"id": settings.ID, "renewal_request_id": nil, "renewal_warned_at": nil})
}

func TestARefusedRenewalWarnsTheOwnerOnce(t *testing.T) {
	s := eetOwner(t)
	emails := mailtest.New(s.client)
	renewed, claim := renewedCertificate(t)
	renewingCA(t, s, httpclienttest.New(s.client).
		Respond(caRequests+"request-1/status", httpclienttest.NewSequence(
			httpclienttest.Text(`{"state":"REJECTED","rejectedReason":"Selhání kontroly parametrů žádosti"}`),
			httpclienttest.Text(`{"state":"ISSUED"}`),
		)).
		Respond(caRequests+"request-1/claim-download", claim))
	eetCertificateExpiresIn(t, s, 25)

	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.Command("eet:send-sales").AssertSuccessful()

	settings := eetSettingsOf(t, s)
	if settings.RenewalError == nil || !strings.Contains(*settings.RenewalError, "Selhání kontroly") || settings.RenewalWarnedAt == nil {
		t.Fatalf("settings %+v", settings)
	}
	sent := emails.Sent[mails.EetCertificateWarning]()
	if len(sent) != 1 || sent[0].Subject != "EET certificate renewal failed – Moje firma" || sent[0].Mailable.Account != "Moje firma" || !strings.Contains(sent[0].Mailable.Reason, "Selhání kontroly") {
		t.Fatalf("warnings %+v", sent)
	}
	s.client.AssertDatabaseHas("todos", db.Values{"account_id": s.account.ID, "kind": "eet_certificate", "resolved_at": nil})
	s.client.Get("/dashboard").AssertProp("eetCertificate.reason", *settings.RenewalError)

	s.client.Travel(24*time.Hour - time.Second)
	s.client.Command("eet:send-sales").AssertSuccessful()
	if got := eetSettingsOf(t, s); got.RenewalFailedAt == nil || !got.RenewalFailedAt.Equal(*settings.RenewalFailedAt) {
		t.Fatal("renewal retried before 24 hours")
	}
	s.client.Travel(time.Second)
	s.client.Command("workflow:recover").AssertSuccessful()
	if !bytes.Equal(eetSettingsOf(t, s).Certificate.Value, renewed) {
		t.Fatal("the retry did not store the renewed certificate")
	}
	s.client.AssertDatabaseMissing("todos", db.Values{"kind": "eet_certificate", "resolved_at": nil})
	s.client.Get("/dashboard").AssertProp("eetCertificate", nil)
}

func TestNoNewCertificateTwentyDaysAheadWarnsTheOwner(t *testing.T) {
	s := eetOwner(t)
	emails := mailtest.New(s.client)
	renewingCA(t, s, httpclienttest.New(s.client).
		Respond(caRequests+"request-1/status", httpclienttest.Text(`{"state":"INPROCESS","pollAfterSeconds":1}`)))

	eetCertificateExpiresIn(t, s, 21)
	s.client.Command("eet:send-sales").AssertSuccessful()
	if len(emails.Sent[mails.EetCertificateWarning]()) != 0 {
		t.Fatal("warned three weeks ahead")
	}
	s.client.Travel(24 * time.Hour)
	s.client.Command("workflow:recover").AssertSuccessful()
	if len(emails.Sent[mails.EetCertificateWarning]()) != 1 {
		t.Fatal("no warning 20 days ahead")
	}
}

func TestAnEetCertificateWarningKeepsItsTodoOnRetryAndIsScopedToItsCompany(t *testing.T) {
	s := eetOwner(t)
	mailtest.New(s.client)
	renewingCA(t, s, httpclienttest.New(s.client).
		Respond(caRequests+"request-1/status", httpclienttest.Text(`{"state":"INPROCESS","pollAfterSeconds":1}`)))
	eetCertificateExpiresIn(t, s, 19)

	s.client.Command("eet:send-sales").AssertSuccessful()
	ctx := s.client.Context()
	todo, err := model.Query[models.Todo]().WhereEq("account_id", s.account.ID).WhereEq("kind", models.TodoEetCertificate).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	other, otherAccount := strangerWithAccount(s.client.NewBrowser())
	other.PasswordConfirmed()
	setUpRenewableEet(t, &eetSetup{client: other})
	if _, err := db.Table("eet_settings").WhereEq("account_id", otherAccount.ID).
		Update(ctx, db.Values{"certificate_expires_at": eetSettingsOf(t, s).CertificateExpiresAt}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Table("eet_settings").WhereEq("account_id", s.account.ID).
		Update(ctx, db.Values{"renewal_warned_at": nil, "renewal_error": "Renewal still pending"}); err != nil {
		t.Fatal(err)
	}

	s.client.Travel(time.Minute)
	s.client.Command("workflow:recover").AssertSuccessful()
	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.AssertDatabaseHas("eet_settings", db.Values{"account_id": s.account.ID, "renewal_warned_at": s.client.Now()}).
		AssertDatabaseCount("todos", 2).
		AssertDatabaseHas("todos", db.Values{
			"id": todo.ID, "account_id": s.account.ID, "key": todo.Key, "detail": nil,
			"created_at": todo.CreatedAt, "updated_at": todo.UpdatedAt,
		}).
		AssertDatabaseHas("todos", db.Values{"account_id": otherAccount.ID, "key": todo.Key, "kind": models.TodoEetCertificate, "detail": nil})
}

func TestASaleWaitingOverADayRaisesATodoUntilItIsRecorded(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	s.eet.Errors = []error{eet.ErrUnavailable, eet.ErrUnavailable}
	inv := eetInvoice(t, s, nil)
	sendQueued(t, s)

	s.client.Travel(23 * time.Hour)
	s.client.Command("todos:scan").AssertSuccessful()
	s.client.AssertDatabaseMissing("todos", db.Values{"account_id": s.account.ID, "kind": models.TodoEetSaleUnsent})

	s.client.Travel(2 * time.Hour)
	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.Command("todos:scan").AssertSuccessful()
	s.client.AssertDatabaseHas("todos", db.Values{"account_id": s.account.ID, "kind": models.TodoEetSaleUnsent, "invoice_id": inv.ID, "resolved_at": nil})

	s.client.Command("eet:send-sales").AssertSuccessful()
	s.client.Command("todos:scan").AssertSuccessful()
	s.client.AssertDatabaseMissing("todos", db.Values{"account_id": s.account.ID, "kind": models.TodoEetSaleUnsent, "resolved_at": nil})
}

func TestEetRetriesOnlyUseCredentialsForTheOriginalEnvironment(t *testing.T) {
	for _, production := range []bool{false, true} {
		t.Run(fmt.Sprintf("production=%t", production), func(t *testing.T) {
			s := eetOwner(t)
			configure := func(prod bool, password string) {
				t.Helper()
				flag := "1"
				if prod {
					flag = "0"
				}
				saveEet(s.client, map[string]string{"playground": flag, "certificate_password": password}).AssertRedirect("/settings/eet")
			}
			configure(production, "original")
			inv := eetInvoice(t, s, nil)
			s.eet.Errors = []error{eet.ErrUnavailable}
			sendQueued(t, s)
			sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
			configure(!production, "other")
			sendQueued(t, s)
			s.client.Attempt(listeners.SendEetSale{SaleID: sale.ID}).AssertSucceeded()
			s.client.Command("eet:send-sales").AssertSuccessful()
			if got := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale); got.Status != models.EetPending || got.Attempts != 1 {
				t.Fatalf("while switched away: %+v", got)
			}
			configure(production, "replacement")
			sendQueued(t, s)
			configure(!production, "other")
			sendQueued(t, s)
			s.client.Command("eet:send-sales").AssertSuccessful()
			var sent []eet.Message
			for _, msg := range s.eet.Sent() {
				if !msg.Verify {
					sent = append(sent, msg)
				}
			}
			if len(sent) != 2 || sent[0].Production != production || sent[0].Password != "original" || sent[1].Production != production || sent[1].Password != "replacement" || !sent[1].Resend {
				t.Fatalf("expected just the original and a retry with the replacement certificate, got %d attempts", len(sent))
			}
			invoicePage(s.client, inv.ID).AssertProp("invoice.eet_sale.status", "recorded")
		})
	}
}

func TestUndoingCancellationAfterEetRejectionLeavesNoReversal(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	inv := eetInvoice(t, s, nil)
	onInvoice(t, s.client, http.MethodPost, inv.ID, "/cancellation", nil)
	s.eet.Errors = []error{eet.ErrRefused}
	sendQueued(t, s)
	onInvoice(t, s.client, http.MethodDelete, inv.ID, "/cancellation", nil)
	s.client.AssertDatabaseMissing("eet_sales", db.Values{"invoice_id": inv.ID, "kind": models.EetSaleKindStorno})
	path := "/invoices/" + itoa(inv.ID)
	submit(t, s.client, http.MethodPut, path, map[string]any{"issued_on": "2026-11-02", "lines": []any{line("Vývoj", "3", "100", "21")}}).AssertRedirect(path)
	sendQueued(t, s)
	sendQueued(t, s)
	s.client.Command("eet:send-sales").AssertSuccessful()
	invoicePage(s.client, inv.ID).AssertProp("invoice.eet_sale.status", "recorded")
	s.client.AssertDatabaseMissing("events", db.Values{"invoice_id": inv.ID, "name": "eet_sale_cancelled"})
}

func TestARejectionStaysInHistoryAndOnlyAnExplicitCorrectionChangesEnvironment(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	inv := eetInvoice(t, s, nil)
	path := "/invoices/" + itoa(inv.ID)
	correct := func() {
		t.Helper()
		s.client.Travel(time.Minute)
		submit(t, s.client, http.MethodPut, path, map[string]any{"issued_on": "2026-11-02", "lines": []any{line("Vývoj", "3", "100", "21")}}).AssertRedirect(path)
		sendQueued(t, s)
	}
	first, second := fmt.Errorf("%w: first", eet.ErrRefused), fmt.Errorf("%w: second", eet.ErrRefused)
	s.eet.Errors = []error{first}
	sendQueued(t, s)
	sale := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	saveEet(s.client, map[string]string{"playground": "0", "certificate_password": "production"}).AssertRedirect("/settings/eet")
	sendQueued(t, s)
	s.client.Command("eet:send-sales").AssertSuccessful()
	if got := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale); got.Status != models.EetRejected || got.Environment != models.EetPlayground || got.Attempts != 1 {
		t.Fatal("a settings change retried or moved a rejection")
	}
	s.eet.Errors = []error{second}
	correct()
	correct()
	confirmed := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	if confirmed.ID != sale.ID || confirmed.Status != models.EetRecorded || confirmed.Environment != models.EetProduction || confirmed.Attempts != 1 {
		t.Fatalf("corrected sale %+v", confirmed)
	}
	events, err := model.Query[models.Event]().WhereEq("invoice_id", inv.ID).WhereEq("name", models.EventEetSaleRejected).OrderBy("id").Get(s.client.Context())
	if err != nil || len(events) != 2 || events[0].Detail == nil || *events[0].Detail != first.Error() || events[1].Detail == nil || *events[1].Detail != second.Error() || !events[1].CreatedAt.After(events[0].CreatedAt) {
		t.Fatalf("rejections %+v, %v", events, err)
	}
	s.client.AssertDatabaseCount("eet_sales", 1)
	s.client.AssertDatabaseCount("eet_sale_attempts", 3)
	for _, want := range []db.Values{
		{"environment": models.EetPlayground, "status": models.EetRejected, "error": first.Error(), "total": "308.64", "attempted_at": events[0].CreatedAt},
		{"environment": models.EetProduction, "status": models.EetRejected, "error": second.Error(), "total": "300.00", "attempted_at": events[1].CreatedAt},
		{"environment": models.EetProduction, "status": models.EetRecorded, "error": nil, "total": "300.00", "attempted_at": *confirmed.RecordedAt},
	} {
		want["account_id"], want["eet_sale_id"], want["resend"] = s.account.ID, sale.ID, false
		s.client.AssertDatabaseHas("eet_sale_attempts", want)
	}
}

func TestAClaimedEetCertificateSurvivesALostAcknowledgement(t *testing.T) {
	for _, state := range []caeet.State{caeet.Delivering, caeet.Finished} {
		t.Run(string(state), func(t *testing.T) {
			s := eetOwner(t, laraveltest.Env(map[string]string{"WORKFLOW_STORE": "database", "QUEUE_CONNECTION": "database"}))
			renewed, claim := renewedCertificate(t)
			encoded := base64.StdEncoding.EncodeToString(renewed)
			ca := renewingCA(t, s, httpclienttest.New(s.client).
				Respond(caRequests+"request-1/status", httpclienttest.NewSequence(
					httpclienttest.Text(`{"state":"ISSUED"}`),
					httpclienttest.JSON(map[string]any{"state": state}),
				)).
				Respond(caRequests+"request-1/claim-download", claim).
				Respond(caRequests+"request-1/ack-download", httpclienttest.NewSequence(
					httpclienttest.JSON(map[string]string{"message": encoded + " " + eetcert.Password}).WithStatus(http.StatusServiceUnavailable),
					httpclienttest.Status(http.StatusNoContent),
				)))
			original := eetSettingsOf(t, s).Certificate.Value
			eetCertificateExpiresIn(t, s, 29)
			s.client.Command("eet:send-sales").AssertSuccessful()
			s.client.Command("queue:work --stop-when-empty").AssertSuccessful()
			if got := eetSettingsOf(t, s); !bytes.Equal(got.Certificate.Value, renewed) || got.RenewalAckID == nil {
				t.Fatal("replacement was lost")
			}
			ctx := s.client.Context()
			for _, table := range []string{"workflow_runs", "workflow_steps", "jobs"} {
				rows, err := db.Select[string](ctx, "select to_jsonb(t)::text from "+table+" t")
				if err != nil || len(rows) == 0 {
					t.Fatalf("read %s: %v", table, err)
				}
				for _, secret := range []string{eetcert.Password, encoded, hex.EncodeToString(renewed), base64.StdEncoding.EncodeToString(original), hex.EncodeToString(original)} {
					if strings.Contains(strings.Join(rows, "\n"), secret) {
						t.Fatalf("certificate material leaked to %s", table)
					}
				}
			}
			if _, err := db.Table("jobs").Delete(ctx); err != nil {
				t.Fatal(err)
			}
			s.client.Travel(time.Hour)
			s.client.Command("workflow:recover").AssertSuccessful()
			s.client.Command("queue:work --stop-when-empty").AssertSuccessful()
			s.client.Command("eet:send-sales").AssertSuccessful()
			s.client.AssertDatabaseCount("workflow_runs", 1).
				AssertDatabaseHas("workflow_runs", db.Values{"status": workflow.Completed}).
				AssertDatabaseHas("eet_settings", db.Values{"account_id": s.account.ID, "renewal_ack_id": nil})
			calls := []string{"GET not-finished", "POST renew", "GET request-1/status", "POST request-1/claim-download", "POST request-1/ack-download", "GET request-1/status"}
			if state == caeet.Delivering {
				calls = append(calls, "POST request-1/ack-download")
			}
			assertCACalls(t, ca, calls...)
			if n, err := model.Query[models.Event]().WhereEq("name", models.EventEetCertificateRenewed).Count(s.client.Context()); err != nil || n != 1 {
				t.Fatalf("renewal events %d, %v", n, err)
			}
		})
	}
}

func TestEetFinalInvoiceRecordsOnlyTheBalanceAfterAnAdvance(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	becomeVatPayer(t, s.client)
	buyer := asseco(t, s.client)
	lines := []any{line("Work", "1", "1000", "21")}
	p := proforma(t, s.client, buyer, "tax_document", lines)
	onInvoice(t, s.client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "484"})
	final := issue(t, s.client, invoiceForm(buyer.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": lines, "fiscalization": true}))
	invoicePage(s.client, final.ID).AssertProp("invoice.payable", "726.00")
	sale := eetSaleOf(t, s.client, final.ID, models.EetSaleKindSale)
	if sale.Total.String() != "726.00" {
		t.Fatalf("EET balance %s, want 726.00", sale.Total)
	}
}

func TestEetReceiptTimesDistinguishContactAndRemoteAdvancesFromTheFinalPayment(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	becomeVatPayer(t, s.client)
	buyer := asseco(t, s.client)
	lines := []any{line("Work", "1", "1000", "21")}
	p := proforma(t, s.client, buyer, "tax_document", lines)
	pay := func(id int64, day, amount, stamp string) {
		onInvoice(t, s.client, http.MethodPost, id, "/payments", map[string]any{"paid_on": day, "amount": amount, "eet_transaction_at": stamp})
	}
	s.client.Get("/invoices/create?settlement=true").AssertOK().AssertProp("values.fiscalization", false)
	s.client.Get("/invoices/create?proforma_id="+itoa(p.ID)).AssertOK().AssertProp("values.fiscalization", false)
	pay(p.ID, "2024-10-14", "121", "")
	s.client.AssertDatabaseCount("eet_sales", 0)
	pay(p.ID, "2024-10-15", "363", "2024-10-15T12:15:00+02:00")
	s.client.AssertDatabaseHas("eet_sales", db.Values{"total": "363.00", "sold_at": time.Date(2024, 10, 15, 10, 15, 0, 0, time.UTC)})
	final := issue(t, s.client, invoiceForm(buyer.ID, map[string]any{"proforma_id": p.ID, "issued_on": "2024-10-31", "lines": lines}))
	s.client.AssertDatabaseCount("eet_sales", 1)
	invoicePage(s.client, final.ID).AssertProp("invoice.eet_payment_available", true)
	path := "/invoices/" + itoa(final.ID)
	submit(t, s.client.From(path), http.MethodPost, path+"/payments", map[string]any{"paid_on": "2024-11-02", "amount": "725", "eet_transaction_at": "2024-11-02T09:30:00+01:00"}).AssertRedirectBackWithErrors("eet_transaction_at")
	s.client.AssertDatabaseCount("eet_sales", 1)
	s.client.AssertDatabaseMissing("invoice_payments", db.Values{"invoice_id": final.ID})
	pay(final.ID, "2024-11-02", "726", "2024-11-02T09:30:00+01:00")
	s.client.AssertDatabaseCount("eet_sales", 2)
	s.client.AssertDatabaseHas("eet_sales", db.Values{"invoice_id": final.ID, "total": "726.00", "sold_at": time.Date(2024, 11, 2, 8, 30, 0, 0, time.UTC)})
}

func TestEetCancellationPreservesAnEarlierRefundInstant(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	inv := eetInvoice(t, s, nil)
	original := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindSale)
	refund := original.SoldAt.Add(time.Hour)
	s.client.TravelTo(refund.Add(time.Hour))
	path := "/invoices/" + itoa(inv.ID)
	for _, stamp := range []string{"2026-12-10T02:00:00", original.SoldAt.Add(-time.Hour).Format(time.RFC3339), refund.Add(2 * time.Hour).Format(time.RFC3339)} {
		assertFlashedError(submit(t, s.client.From(path), http.MethodPost, path+"/cancellation", map[string]any{"refunded_at": stamp}), "EET_REFUND_TIME_INVALID")
		s.client.AssertDatabaseCount("eet_sales", 1)
		s.client.AssertDatabaseMissing("events", db.Values{"invoice_id": inv.ID, "name": models.EventInvoiceCancelled})
	}
	onInvoice(t, s.client, http.MethodPost, inv.ID, "/cancellation", map[string]any{"refunded_at": refund.Format(time.RFC3339)})
	reversal := eetSaleOf(t, s.client, inv.ID, models.EetSaleKindStorno)
	if !reversal.SoldAt.Equal(refund) {
		t.Fatalf("reported refund at %s, want %s", reversal.SoldAt, refund)
	}
}

func TestEetPartialRefundsUseTheirOwnInstantsAndPreventASecondFullReversal(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	becomeVatPayer(t, s.client)
	buyer := asseco(t, s.client)
	original := issue(t, s.client, invoiceForm(buyer.ID, map[string]any{"fiscalization": true, "lines": []any{line("Parts", "1", "1000", "21")}}))
	sale := eetSaleOf(t, s.client, original.ID, models.EetSaleKindSale)
	s.client.TravelTo(sale.SoldAt.Add(3 * time.Hour))
	for index, amount := range []string{"-200", "-800"} {
		at := sale.SoldAt.Add(time.Duration(index+1) * time.Hour).Truncate(time.Second)
		form := invoiceForm(buyer.ID, map[string]any{"fiscalization": true, "document_type": "correction", "corrected_invoice_id": original.ID, "note": "Returned parts", "lines": []any{line("Parts", "1", amount, "21")}, "eet_transaction_at": at.Format(time.RFC3339)})
		correction := issue(t, s.client, form)
		recorded := eetSaleOf(t, s.client, correction.ID, models.EetSaleKindSale)
		if !recorded.SoldAt.Equal(at) || recorded.Total.String() != []string{"-242.00", "-968.00"}[index] {
			t.Fatalf("refund %d: %s at %s, expected time %s", index, recorded.Total, recorded.SoldAt, at)
		}
	}
	path := "/invoices/" + itoa(original.ID)
	assertFlashedError(submit(t, s.client.From(path), http.MethodPost, path+"/cancellation", nil), "INVOICE_STATE_UNCHANGED")
	s.client.AssertDatabaseCount("eet_sales", 3)
	s.client.AssertDatabaseMissing("events", db.Values{"invoice_id": original.ID, "name": models.EventInvoiceCancelled})
}

func TestEetIssuanceUsesTheInstructionTimeAndRollsBackInvalidInstants(t *testing.T) {
	s := eetOwner(t)
	setUpEet(t, s)
	form := invoiceForm(asseco(t, s.client).ID, map[string]any{"fiscalization": true})
	for _, stamp := range []string{"2026-12-10T12:15:00", "2026-12-10T13:00:01+01:00"} {
		form["eet_transaction_at"] = stamp
		submit(t, s.client.From("/invoices/create"), http.MethodPost, "/invoices", form).AssertRedirectBackWithErrors("eet_transaction_at")
		s.client.AssertDatabaseCount("invoices", 0)
		s.client.AssertDatabaseCount("eet_sales", 0)
	}
	form["eet_transaction_at"] = "2026-12-10T12:15:00+01:00"
	inv := issue(t, s.client, form)
	sendQueued(t, s)
	sent := s.eet.Sent()
	client, err := gobleet.New()
	if err != nil {
		t.Fatal(err)
	}
	message, err := client.NewSale(sent[len(sent)-1].Envelope)
	if err != nil || message.Data.SoldAt != "2026-12-10T12:15:00+01:00" || message.Data.Number != *inv.Number {
		t.Fatalf("message %+v, %v", message, err)
	}
}
