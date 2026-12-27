package feature_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/models"
	"app/support/tax/countries/de"
)

type bankAccount struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Currency  string `json:"currency"`
	IsDefault bool   `json:"is_default"`
}

func addBankAccount(t *testing.T, client *laraveltest.Client, fields map[string]any) models.BankAccount {
	t.Helper()
	client.PasswordConfirmed()
	submit(t, client, http.MethodPost, "/settings/bank-accounts", fields).AssertRedirect("/settings/bank-accounts").AssertValid()
	added, err := model.Query[models.BankAccount]().WhereEq("name", fields["name"]).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return added
}

func bankAccountsOf(client *laraveltest.Client) []bankAccount {
	return client.Get("/settings/bank-accounts").AssertOK().AssertInertia("BankAccounts/Index").Prop[[]bankAccount]("bankAccounts")
}

func TestTheFirstBankAccountBecomesTheDefault(t *testing.T) {
	client, account := ownerClient(t)

	client.PasswordConfirmed()
	created := submit(t, client, http.MethodPost, "/settings/bank-accounts", map[string]any{"name": "Fio", "currency": "czk", "iban": "cz6508000000192000145399", "swift_bic": "fiobczpp", "initial_balance": "1250.50"}).
		AssertRedirect("/settings/bank-accounts").AssertFlash("toast.code", "BANK_ACCOUNT_CREATED").
		AssertProp("bankAccounts.0.is_default", true).AssertProp("bankAccounts.0.currency", "CZK").
		AssertProp("bankAccounts.0.iban", "CZ6508000000192000145399").AssertProp("bankAccounts.0.initial_balance", "1250.50")
	created.AssertFlash("createdSettingId", created.Prop[int64]("bankAccounts.0.id"))
	second := addBankAccount(t, client, map[string]any{"name": "Revolut EUR", "currency": "EUR"})

	client.AssertDatabaseHas("bank_accounts", db.Values{"account_id": account.ID, "name": "Fio", "is_default": true})
	if second.IsDefault {
		t.Fatal("the second account became the default")
	}
}

func TestMakingAnotherAccountTheDefault(t *testing.T) {
	client, _ := ownerClient(t)
	first := addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "CZK"})
	second := addBankAccount(t, client, map[string]any{"name": "KB", "currency": "CZK"})

	submit(t, client, http.MethodPut, "/settings/bank-accounts/"+itoa(second.ID), map[string]any{"name": "KB", "currency": "CZK", "is_default": true}).
		AssertRedirect("/settings/bank-accounts")

	client.AssertDatabaseHas("bank_accounts", db.Values{"id": first.ID, "is_default": false})
	list := bankAccountsOf(client)
	if len(list) != 2 || list[0].ID != second.ID || !list[0].IsDefault {
		t.Fatalf("accounts %+v", list)
	}
}

func TestAnInactiveAccountCannotBeTheDefault(t *testing.T) {
	client, _ := ownerClient(t)
	addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "CZK"})
	spare := addBankAccount(t, client, map[string]any{"name": "KB", "currency": "CZK"})
	if _, err := model.Query[models.BankAccount]().WhereEq("id", spare.ID).Update(client.Context(), db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}

	submit(t, client.From("/settings/bank-accounts"), http.MethodPut, "/settings/bank-accounts/"+itoa(spare.ID), map[string]any{"name": "KB", "currency": "CZK", "is_default": true}).
		AssertRedirectBackWithErrors("is_default").AssertInvalidMessage("is_default", "An inactive account cannot be the default")
	client.AssertDatabaseHas("bank_accounts", db.Values{"id": spare.ID, "is_default": false})
}

func TestTheDefaultBankAccountCannotBeDeleted(t *testing.T) {
	client, _ := ownerClient(t)
	first := addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "CZK"})
	second := addBankAccount(t, client, map[string]any{"name": "KB", "currency": "CZK"})

	assertFlashedError(client.From("/settings/bank-accounts").Delete("/settings/bank-accounts/"+itoa(first.ID)), "BANK_ACCOUNT_DEFAULT").
		AssertRedirect("/settings/bank-accounts").AssertInertia("BankAccounts/Index")
	client.AssertDatabaseHas("bank_accounts", db.Values{"id": first.ID, "is_default": true})
	client.Delete("/settings/bank-accounts/"+itoa(second.ID)).AssertRedirect("/settings/bank-accounts").AssertFlash("toast.code", "BANK_ACCOUNT_DELETED")
	client.AssertDatabaseMissing("bank_accounts", db.Values{"id": second.ID})
}

func TestBankAccountsAreValidatedAndScopedToTheAccount(t *testing.T) {
	client, _ := ownerClient(t)
	foreign := addBankAccount(t, stranger(client), map[string]any{"name": "Cizí", "currency": "CZK"})

	client.PasswordConfirmed()
	submit(t, client, http.MethodPost, "/settings/bank-accounts", map[string]any{"name": "", "currency": "XYZ"}).AssertInvalid("name", "currency")
	submit(t, client, http.MethodPost, "/settings/bank-accounts", map[string]any{"name": "", "currency": "nzd"}).AssertInvalid("name").AssertValid("currency")
	submit(t, client, http.MethodPost, "/settings/bank-accounts", map[string]any{"name": "Fio", "currency": "CZK", "iban": "CZ6508000000192000145398", "swift_bic": "FIOB"}).
		AssertInvalid("iban", "swift_bic")
	assertErrorPage(submit(t, client, http.MethodPut, "/settings/bank-accounts/"+itoa(foreign.ID), map[string]any{"name": "Moje", "currency": "CZK"}), http.StatusNotFound)
	assertErrorPage(client.Delete("/settings/bank-accounts/"+itoa(foreign.ID)), http.StatusNotFound)
	client.AssertDatabaseHas("bank_accounts", db.Values{"id": foreign.ID, "name": "Cizí"})
	if list := bankAccountsOf(client); len(list) != 0 {
		t.Fatalf("sees %+v", list)
	}
}

func TestAnInvoiceGetsTheDefaultAccountOrOneInItsCurrency(t *testing.T) {
	client, account := ownerClient(t)
	czk := addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "CZK"})
	eur := addBankAccount(t, client, map[string]any{"name": "Revolut", "currency": "EUR"})

	picked, err := actions.PickBankAccount(client.Context(), account.ID, "EUR")
	if err != nil || picked.ID != czk.ID {
		t.Fatalf("without autoset: %+v %v", picked, err)
	}
	submit(t, client, http.MethodPut, "/settings/documents", documentsForm(map[string]any{"currency": "CZK", "default_vat_rate": 21, "autoset_bank_account_by_currency": true})).AssertValid()
	if picked, err = actions.PickBankAccount(client.Context(), account.ID, "EUR"); err != nil || picked.ID != eur.ID {
		t.Fatalf("by currency: %+v %v", picked, err)
	}
	if picked, err = actions.PickBankAccount(client.Context(), account.ID, "USD"); err != nil || picked.ID != czk.ID {
		t.Fatalf("no account in USD: %+v %v", picked, err)
	}
}

type exchangeRate struct {
	ID       int64  `json:"id"`
	Currency string `json:"currency"`
	Rate     string `json:"rate"`
}

func TestDocumentRateUsesTheDatedCNBFixingAndPrefersAFixedRate(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-05"))
	const endpoint = "https://www.cnb.cz/en/financial-markets/foreign-exchange-market/central-bank-exchange-rate-fixing/central-bank-exchange-rate-fixing/daily.txt*"
	fx := httpclienttest.New(client).Respond(endpoint, httpclienttest.Text("04 Dec 2026 #233\nCountry|Currency|Amount|Code|Rate\nJapan|yen|100|JPY|14.026\n")).PreventStrayRequests()
	lookup := func() *webtest.Response {
		return lookUpOnForm(client, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "JPY", "rate_date": "2026-12-05"})
	}
	lookup().AssertProp("exchangeRate.rate", "0.140260").AssertProp("exchangeRate.published_on", "2026-12-04").AssertProp("exchangeRate.fixed", false)
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "JPY", "rate": "0.14"}).AssertRedirect("/settings/exchange-rates")
	lookup().AssertProp("exchangeRate.rate", "0.140000").AssertProp("exchangeRate.fixed", true)
	fx.AssertSentCount(1)
}

func TestCurrencyChoicesStartWithTheIssuersCurrency(t *testing.T) {
	for _, tc := range []struct{ country, local string }{
		{"DE", "EUR"}, {"US", "USD"}, {"GB", "GBP"}, {"SK", "EUR"}, {"JP", "JPY"}, {"CZ", "CZK"},
	} {
		t.Run(tc.country, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, tc.country)
			currencies := client.Get("/settings/documents").AssertOK().AssertProp("currencies.0", tc.local).Prop[[]string]("currencies")
			if len(currencies) != len(models.Currencies) || slices.Contains(currencies[1:], tc.local) || !slices.Contains(currencies, "CZK") {
				t.Fatalf("unexpected currency choices %v", currencies)
			}
			client.Get("/invoices/create").AssertOK().AssertProp("currencies.0", tc.local)
			client.Get("/bank/accounts").AssertOK().AssertProp("currencies.0", tc.local)
		})
	}
}

func TestForeignIssuersCanSetACrownRateWithoutContactingADailyProvider(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "SK")
	client.TravelTo(day(t, "2026-12-05"))
	fx := httpclienttest.New(client)
	lookup := func() *webtest.Response {
		return lookUpOnForm(client, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "CZK", "rate_date": "2026-12-04"})
	}
	lookup().AssertProp("exchangeRate.rate", nil).AssertProp("exchangeRate.fixed", false)
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "CZK", "rate": "0.04"}).AssertRedirect("/settings/exchange-rates")
	lookup().AssertProp("exchangeRate.rate", "0.040000").AssertProp("exchangeRate.fixed", true)
	fx.AssertNothingSent()
}

func TestFixedExchangeRates(t *testing.T) {
	client, _ := ownerClient(t)

	page := submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "eur", "rate": "24.355"}).
		AssertRedirect("/settings/exchange-rates").AssertInertia("ExchangeRates/Index").AssertFlash("toast.code", "EXCHANGE_RATE_CREATED").
		AssertProp("rates.0.currency", "EUR").AssertProp("rates.0.rate", "24.355000")
	rate := page.Prop[exchangeRate]("rates.0")
	page.AssertFlash("createdSettingId", rate.ID)
	submit(t, client.From("/settings/exchange-rates"), http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "25"}).
		AssertRedirectBackWithErrors("currency").AssertInvalidMessage("currency", "A fixed rate for this currency already exists")
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "CZK", "rate": "1"}).AssertInvalid("currency")
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "USD", "rate": "-1"}).AssertInvalid("rate")
	submit(t, client, http.MethodPut, "/settings/exchange-rates/"+itoa(rate.ID), map[string]any{"rate": "25.1"}).
		AssertRedirect("/settings/exchange-rates").AssertProp("rates.0.rate", "25.100000")

	list := client.Get("/settings/exchange-rates").AssertOK()
	available := list.Prop[[]string]("available")
	if len(list.Prop[[]exchangeRate]("rates")) != 1 || slices.Contains(available, "EUR") || slices.Contains(available, "CZK") || !slices.Contains(available, "USD") {
		t.Fatalf("available %v", available)
	}
	client.Delete("/settings/exchange-rates/"+itoa(rate.ID)).AssertRedirect("/settings/exchange-rates").AssertPropCount("rates", 0)
}

func TestAnotherAccountsExchangeRateIsNotFound(t *testing.T) {
	client, _ := ownerClient(t)
	foreign := stranger(client)
	submit(t, foreign, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "25"}).AssertValid()
	rate, err := model.Query[models.ExchangeRate]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	assertErrorPage(submit(t, client, http.MethodPut, "/settings/exchange-rates/"+itoa(rate.ID), map[string]any{"rate": "1"}), http.StatusNotFound)
	assertErrorPage(client.Delete("/settings/exchange-rates/"+itoa(rate.ID)), http.StatusNotFound)
	client.Get("/settings/exchange-rates").AssertPropCount("rates", 0)
	client.AssertDatabaseHas("exchange_rates", db.Values{"id": rate.ID, "account_id": rate.AccountID, "rate": "25"})
}

func TestReadersCannotChangeBankAccounts(t *testing.T) {
	client, account := ownerClient(t)
	reader := joined(client, account, models.RoleRead)

	reader.Get("/settings/bank-accounts").AssertOK().AssertInertia("BankAccounts/Index")
	assertErrorPage(submit(t, reader, http.MethodPost, "/settings/bank-accounts", map[string]any{"name": "Fio", "currency": "CZK"}), http.StatusForbidden)
	client.AssertDatabaseMissing("bank_accounts", db.Values{"account_id": account.ID, "name": "Fio"})
}

func TestDomesticBankSuggestionsWarnWithoutBlockingAnInvalidChecksum(t *testing.T) {
	client, _ := ownerClient(t)
	for _, path := range []string{"/contacts/create", "/settings/bank-accounts"} {
		for _, test := range []struct {
			number, iban string
			valid        bool
		}{
			{"19-2000145399/0800", "CZ6508000000192000145399", true},
			{"2000145399/0800", "CZ7908000000002000145399", true},
			{"2000145398/0800", "CZ0908000000002000145398", false},
			{"18-2000145399/0800", "CZ3008000000182000145399", false},
		} {
			lookUpOnForm(client, path, "bankDetails", map[string]any{"domestic_account": test.number}).AssertProp("bankDetails.iban", test.iban).AssertProp("bankDetails.swift_bic", "GIBACZPXXXX").AssertProp("bankDetails.valid", test.valid)
		}
	}
}

func TestDomesticBankSuggestionsComeOnlyFromTheIssuersCountry(t *testing.T) {
	for _, country := range []string{"DE", "US"} {
		t.Run(country, func(t *testing.T) {
			client, account := ownerClient(t)
			from, _ := de.BankDirectoryValidity()
			client.TravelTo(from.AddDays(1).In(time.UTC))
			companyIn(t, client, account, country)
			for _, path := range []string{"/contacts/create", "/settings/bank-accounts"} {
				lookUpOnForm(client, path, "bankDetails", map[string]any{"domestic_account": "2000145399/0800"}).AssertProp("bankDetails", nil)
				got := lookUpOnForm(client, path, "bankDetails", map[string]any{"domestic_account": "DE89 3704 0044 0532 0130 00"})
				if country == "DE" {
					got.AssertProp("bankDetails.name", "Commerzbank").AssertProp("bankDetails.swift_bic", "COBADEFFXXX")
				} else {
					got.AssertProp("bankDetails", nil)
				}
			}
		})
	}
}

func TestFixedExchangeRateOnlyAppliesDuringItsInclusivePeriod(t *testing.T) {
	s := newInvoicesAPI(t)
	path := "/settings/exchange-rates"
	created := submit(t, s.web, http.MethodPost, path, map[string]any{"currency": "EUR", "rate": "24.285", "valid_from": "2026-01-12", "valid_until": "2026-01-31"}).AssertRedirect(path)
	rate := created.Prop[exchangeRate]("rates.0")
	for _, on := range []string{"2026-01-12", "2026-01-31"} {
		s.create(t, map[string]any{"issued_on": "2026-01-31", "taxable_fulfillment_due": on, "currency": "EUR", "lines": []any{line("Parts", "1", "100", "0")}})
	}
	s.guest.AssertDatabaseHas("invoices", db.Values{"exchange_rate": "24.285", "total_local": "2428.50"})
	for _, on := range []string{"2026-01-02", "2026-02-01"} {
		body := invoiceForm(s.buyer.ID, map[string]any{"issued_on": "2026-01-31", "taxable_fulfillment_due": on, "currency": "EUR", "lines": []any{line("Parts", "1", "100", "0")}})
		assertAPIError(s.api.PostJSON(s.path("/invoices"), body), http.StatusBadRequest, "DOCUMENT_EXCHANGE_RATE_REQUIRED")
	}
	s.guest.AssertDatabaseCount("invoices", 2)
	submit(t, s.web, http.MethodPut, path+"/"+itoa(rate.ID), map[string]any{"rate": "30", "valid_from": "2026-01-12", "valid_until": "2026-01-11"}).AssertInvalid("valid_until")
	s.guest.AssertDatabaseHas("exchange_rates", db.Values{"id": rate.ID, "rate": "24.285", "valid_from": "2026-01-12", "valid_until": "2026-01-31"})
}

func TestSuccessiveExchangeRatesKeepTheirOwnTaxDatesAndRejectOverlap(t *testing.T) {
	s := newInvoicesAPI(t)
	path := "/settings/exchange-rates"
	jan := map[string]any{"currency": "EUR", "rate": "24.285", "valid_from": "2026-01-12", "valid_until": "2026-01-31"}
	feb := map[string]any{"currency": "EUR", "rate": "25", "valid_from": "2026-02-01", "valid_until": "2026-02-28"}
	submit(t, s.web, http.MethodPost, path, jan).AssertRedirect(path)
	page := submit(t, s.web, http.MethodPost, path, feb).AssertRedirect(path).AssertPropCount("rates", 2)
	rate := page.Prop[exchangeRate]("rates.1")
	feb["valid_from"] = "2026-01-31"
	submit(t, s.web.From(path), http.MethodPost, path, feb).AssertInvalidMessage("currency", "A fixed rate for this currency already exists")
	submit(t, s.web.From(path), http.MethodPut, path+"/"+itoa(rate.ID), feb).AssertInvalidMessage("valid_until", "A fixed rate for this currency already exists")
	s.guest.AssertDatabaseCount("exchange_rates", 2)
	for on, want := range map[string]string{"2026-01-31": "24.285000", "2026-02-01": "25.000000"} {
		lookUpOnForm(s.web, "/invoices/create", "exchangeRate", map[string]any{"rate_currency": "EUR", "rate_date": on}).AssertProp("exchangeRate.rate", want)
	}
}

func TestGermanBankDirectoryOnlySuggestsDuringItsValidityPeriod(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	from, until := de.BankDirectoryValidity()
	for _, tc := range []struct {
		on     date.Date
		active bool
	}{{from.AddDays(-1), false}, {from, true}, {until, true}, {until.AddDays(1), false}} {
		client.TravelTo(tc.on.In(time.UTC))
		for _, path := range []string{"/contacts/create", "/settings/bank-accounts"} {
			got := lookUpOnForm(client, path, "bankDetails", map[string]any{"domestic_account": "de89 3704 0044 0532 0130 00"})
			if tc.active {
				got.AssertProp("bankDetails.iban", "DE89370400440532013000").AssertProp("bankDetails.swift_bic", "COBADEFFXXX")
			} else {
				got.AssertProp("bankDetails", nil)
			}
		}
	}
}
