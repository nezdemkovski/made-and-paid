package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

func stored[T any](t *testing.T, client *laraveltest.Client, id int64) T {
	t.Helper()
	v, err := model.Query[T]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func assertText(t *testing.T, field string, got *string, want any) {
	t.Helper()
	switch w := want.(type) {
	case nil:
		if got != nil {
			t.Fatalf("%s = %q, want none", field, *got)
		}
	case string:
		if got == nil || *got != w {
			t.Fatalf("%s = %v, want %q", field, got, w)
		}
	}
}

func withDefaultNotes(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	submit(t, client, http.MethodPut, "/settings/documents", documentsForm(map[string]any{
		"currency": "CZK", "invoice_note": "Výchozí poznámka", "footer_note": "Výchozí patička",
		"payment_method": "custom", "custom_payment_method": "Zápočtem",
	})).AssertRedirect("/settings/documents")
}

func without(form map[string]any, keys ...string) map[string]any {
	for _, k := range keys {
		delete(form, k)
	}
	return form
}

func TestClearingTextFieldsOnAnInvoiceSavesThem(t *testing.T) {
	client, _ := ownerClient(t)
	withDefaultNotes(t, client)
	buyer := asseco(t, client)
	filled := map[string]any{"order_number": "OBJ-1", "note": "Poznámka", "footer_note": "Patička", "private_note": "Interní", "custom_payment_method": "Barterem"}

	inv := issue(t, client, invoiceForm(buyer.ID, filled))
	assertText(t, "order_number", stored[models.Invoice](t, client, inv.ID).OrderNumber, "OBJ-1")

	submit(t, client, http.MethodPut, "/invoices/"+itoa(inv.ID), invoiceForm(buyer.ID, map[string]any{
		"order_number": "", "note": "", "footer_note": "  ", "private_note": nil, "custom_payment_method": "",
	})).AssertRedirect("/invoices/" + itoa(inv.ID))
	got := stored[models.Invoice](t, client, inv.ID)
	assertText(t, "order_number", got.OrderNumber, nil)
	assertText(t, "note", got.Note, nil)
	assertText(t, "footer_note", got.FooterNote, nil)
	assertText(t, "private_note", got.PrivateNote, nil)
	assertText(t, "custom_payment_method", got.CustomPaymentMethod, nil)

	submit(t, client, http.MethodPut, "/invoices/"+itoa(inv.ID), invoiceForm(buyer.ID, filled)).AssertRedirect("/invoices/" + itoa(inv.ID))
	submit(t, client, http.MethodPut, "/invoices/"+itoa(inv.ID), invoiceForm(buyer.ID, nil)).AssertRedirect("/invoices/" + itoa(inv.ID))
	got = stored[models.Invoice](t, client, inv.ID)
	assertText(t, "order_number", got.OrderNumber, "OBJ-1")
	assertText(t, "note", got.Note, "Poznámka")
	assertText(t, "footer_note", got.FooterNote, "Patička")
	assertText(t, "private_note", got.PrivateNote, "Interní")
	assertText(t, "custom_payment_method", got.CustomPaymentMethod, "Barterem")
}

func TestANewInvoiceTakesTheDefaultNotesOnlyForFieldsLeftOut(t *testing.T) {
	client, _ := ownerClient(t)
	withDefaultNotes(t, client)
	buyer := asseco(t, client)

	cleared := issue(t, client, invoiceForm(buyer.ID, map[string]any{"note": "", "custom_payment_method": nil}))
	got := stored[models.Invoice](t, client, cleared.ID)
	assertText(t, "note", got.Note, nil)
	assertText(t, "custom_payment_method", got.CustomPaymentMethod, nil)
	assertText(t, "footer_note", got.FooterNote, "Výchozí patička")

	defaulted := stored[models.Invoice](t, client, issue(t, client, invoiceForm(buyer.ID, nil)).ID)
	assertText(t, "note", defaulted.Note, "Výchozí poznámka")
	assertText(t, "custom_payment_method", defaulted.CustomPaymentMethod, "Zápočtem")
}

func TestClearingTextFieldsOnAnEstimateSavesThem(t *testing.T) {
	client, _ := ownerClient(t)
	withDefaultNotes(t, client)
	buyer := asseco(t, client)
	filled := map[string]any{"order_number": "OBJ-1", "note": "Poznámka", "footer_note": "Patička", "private_note": "Interní"}

	e := offer(t, client, estimateForm(buyer.ID, filled))
	submit(t, client, http.MethodPut, "/estimates/"+itoa(e.ID), estimateForm(buyer.ID, map[string]any{
		"order_number": "", "note": "", "footer_note": nil, "private_note": "",
	})).AssertRedirect("/estimates/" + itoa(e.ID))
	got := stored[models.Estimate](t, client, e.ID)
	assertText(t, "order_number", got.OrderNumber, nil)
	assertText(t, "note", got.Note, nil)
	assertText(t, "footer_note", got.FooterNote, nil)
	assertText(t, "private_note", got.PrivateNote, nil)

	submit(t, client, http.MethodPut, "/estimates/"+itoa(e.ID), estimateForm(buyer.ID, filled)).AssertRedirect("/estimates/" + itoa(e.ID))
	submit(t, client, http.MethodPut, "/estimates/"+itoa(e.ID), estimateForm(buyer.ID, nil)).AssertRedirect("/estimates/" + itoa(e.ID))
	got = stored[models.Estimate](t, client, e.ID)
	assertText(t, "order_number", got.OrderNumber, "OBJ-1")
	assertText(t, "note", got.Note, "Poznámka")
	assertText(t, "private_note", got.PrivateNote, "Interní")

	fresh := stored[models.Estimate](t, client, offer(t, client, estimateForm(buyer.ID, map[string]any{"note": ""})).ID)
	assertText(t, "note", fresh.Note, nil)
	assertText(t, "footer_note", fresh.FooterNote, "Výchozí patička")
}

func TestClearingTextFieldsOnAnExpenseSavesThem(t *testing.T) {
	client, _ := ownerClient(t)
	supplier := asseco(t, client)
	filled := map[string]any{
		"original_number": "FV-1", "payment_reference": "1001", "description": "Nájem", "private_note": "Interní",
		"payment_method": "custom", "custom_payment_method": "Zápočtem", "iban": "CZ6508000000192000145399",
	}

	e := record(t, client, expenseForm(supplier.ID, filled))
	submit(t, client, http.MethodPut, "/expenses/"+itoa(e.ID), expenseForm(supplier.ID, map[string]any{
		"original_number": "", "payment_reference": nil, "description": "", "private_note": "", "payment_method": "custom", "custom_payment_method": "", "iban": "",
	})).AssertRedirect("/expenses/" + itoa(e.ID))
	got := stored[models.Expense](t, client, e.ID)
	assertText(t, "original_number", got.OriginalNumber, nil)
	assertText(t, "payment_reference", got.PaymentReference, nil)
	assertText(t, "description", got.Description, nil)
	assertText(t, "private_note", got.PrivateNote, nil)
	assertText(t, "custom_payment_method", got.CustomPaymentMethod, nil)
	assertText(t, "iban", got.IBAN, nil)

	submit(t, client, http.MethodPut, "/expenses/"+itoa(e.ID), expenseForm(supplier.ID, filled)).AssertRedirect("/expenses/" + itoa(e.ID))
	submit(t, client, http.MethodPut, "/expenses/"+itoa(e.ID), without(expenseForm(supplier.ID, filled),
		"original_number", "payment_reference", "description", "private_note", "custom_payment_method", "iban")).AssertRedirect("/expenses/" + itoa(e.ID))
	got = stored[models.Expense](t, client, e.ID)
	assertText(t, "original_number", got.OriginalNumber, "FV-1")
	assertText(t, "payment_reference", got.PaymentReference, "1001")
	assertText(t, "description", got.Description, "Nájem")
	assertText(t, "private_note", got.PrivateNote, "Interní")
	assertText(t, "custom_payment_method", got.CustomPaymentMethod, "Zápočtem")
	assertText(t, "iban", got.IBAN, "CZ6508000000192000145399")
}

func TestClearingTextFieldsOnTemplatesSavesThem(t *testing.T) {
	client, _ := ownerClient(t)
	withDefaultNotes(t, client)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	filled := map[string]any{"order_number": "OBJ-1", "note": "Poznámka", "footer_note": "Patička", "custom_payment_method": "Barterem"}

	g := saveGenerator(t, client, generatorForm(buyer.ID, filled))
	submit(t, client, http.MethodPut, "/generators/"+itoa(g.ID), generatorForm(buyer.ID, map[string]any{
		"order_number": "", "note": nil, "footer_note": "", "custom_payment_method": "",
	})).AssertRedirect("/generators/" + itoa(g.ID))
	got := stored[models.Generator](t, client, g.ID)
	assertText(t, "order_number", got.OrderNumber, nil)
	assertText(t, "note", got.Note, nil)
	assertText(t, "footer_note", got.FooterNote, nil)
	assertText(t, "custom_payment_method", got.CustomPaymentMethod, nil)

	submit(t, client, http.MethodPut, "/generators/"+itoa(g.ID), generatorForm(buyer.ID, filled)).AssertRedirect("/generators/" + itoa(g.ID))
	submit(t, client, http.MethodPut, "/generators/"+itoa(g.ID), generatorForm(buyer.ID, nil)).AssertRedirect("/generators/" + itoa(g.ID))
	got = stored[models.Generator](t, client, g.ID)
	assertText(t, "order_number", got.OrderNumber, "OBJ-1")
	assertText(t, "note", got.Note, "Poznámka")
	assertText(t, "custom_payment_method", got.CustomPaymentMethod, "Barterem")

	fresh := stored[models.Generator](t, client, saveGenerator(t, client, generatorForm(buyer.ID, nil)).ID)
	assertText(t, "custom_payment_method", fresh.CustomPaymentMethod, "Zápočtem")

	supplier := addContact(t, client, map[string]any{"name": "Pronajímatel"})
	filled = map[string]any{"description": "Kancelář", "payment_reference": "2002", "original_number": "N-1"}
	eg := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, filled))
	submit(t, client, http.MethodPut, "/expense-generators/"+itoa(eg.ID), expenseGeneratorForm(supplier.ID, map[string]any{
		"description": "", "payment_reference": nil, "original_number": "",
	})).AssertRedirect("/expense-generators/" + itoa(eg.ID))
	gotExpense := stored[models.ExpenseGenerator](t, client, eg.ID)
	assertText(t, "description", gotExpense.Description, nil)
	assertText(t, "payment_reference", gotExpense.PaymentReference, nil)
	assertText(t, "original_number", gotExpense.OriginalNumber, nil)

	submit(t, client, http.MethodPut, "/expense-generators/"+itoa(eg.ID), expenseGeneratorForm(supplier.ID, filled)).AssertRedirect("/expense-generators/" + itoa(eg.ID))
	submit(t, client, http.MethodPut, "/expense-generators/"+itoa(eg.ID), expenseGeneratorForm(supplier.ID, nil)).AssertRedirect("/expense-generators/" + itoa(eg.ID))
	gotExpense = stored[models.ExpenseGenerator](t, client, eg.ID)
	assertText(t, "description", gotExpense.Description, "Kancelář")
	assertText(t, "payment_reference", gotExpense.PaymentReference, "2002")
}

func assertID(t *testing.T, field string, got *int64, want any) {
	t.Helper()
	switch w := want.(type) {
	case nil:
		if got != nil {
			t.Fatalf("%s = %d, want none", field, *got)
		}
	case int64:
		if got == nil {
			t.Fatalf("%s = none, want %d", field, w)
		}
		if *got != w {
			t.Fatalf("%s = %d, want %d", field, *got, w)
		}
	}
}

func TestClearingAnInvoicesBankAccountGoesBackToTheDefault(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	fio := addBankAccount(t, client, map[string]any{"name": "Fio", "currency": "CZK"})
	kb := addBankAccount(t, client, map[string]any{"name": "KB", "currency": "CZK"})
	foreign := addBankAccount(t, stranger(client), map[string]any{"name": "Cizí účet", "currency": "CZK"})

	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"bank_account_id": kb.ID}))
	path := "/invoices/" + itoa(inv.ID)
	assertID(t, "bank_account_id", stored[models.Invoice](t, client, inv.ID).BankAccountID, kb.ID)

	submit(t, client, http.MethodPut, path, invoiceForm(buyer.ID, nil)).AssertRedirect(path)
	assertID(t, "bank_account_id", stored[models.Invoice](t, client, inv.ID).BankAccountID, kb.ID)

	submit(t, client, http.MethodPut, path, invoiceForm(buyer.ID, map[string]any{"bank_account_id": nil})).AssertRedirect(path)
	assertID(t, "bank_account_id", stored[models.Invoice](t, client, inv.ID).BankAccountID, fio.ID)

	submit(t, client, http.MethodPut, path, invoiceForm(buyer.ID, map[string]any{"bank_account_id": kb.ID})).AssertRedirect(path)
	assertErrorPage(submit(t, client, http.MethodPut, path, invoiceForm(buyer.ID, map[string]any{"bank_account_id": foreign.ID})), http.StatusNotFound)
	assertID(t, "bank_account_id", stored[models.Invoice](t, client, inv.ID).BankAccountID, kb.ID)

	fresh := issue(t, client, invoiceForm(buyer.ID, map[string]any{"bank_account_id": nil}))
	assertID(t, "bank_account_id", stored[models.Invoice](t, client, fresh.ID).BankAccountID, fio.ID)
}

func TestClearingADraftInvoicesContactSavesIt(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	foreign := addContact(t, stranger(client), map[string]any{"name": "Cizí klient"})
	draft := issue(t, client, invoiceForm(buyer.ID, map[string]any{"draft": true}))
	path := "/invoices/" + itoa(draft.ID)

	submit(t, client, http.MethodPut, path, without(invoiceForm(buyer.ID, map[string]any{"draft": true}), "contact_id")).AssertRedirect(path)
	assertID(t, "contact_id", stored[models.Invoice](t, client, draft.ID).ContactID, buyer.ID)

	assertFieldError := func(form map[string]any) {
		t.Helper()
		submit(t, client.From(path+"/edit"), http.MethodPut, path, form).AssertRedirectBackWithErrors("contact_id")
		assertID(t, "contact_id", stored[models.Invoice](t, client, draft.ID).ContactID, buyer.ID)
	}
	assertFieldError(invoiceForm(foreign.ID, map[string]any{"draft": true}))
	assertFieldError(invoiceForm(buyer.ID, map[string]any{"draft": false, "contact_id": nil}))

	submit(t, client, http.MethodPut, path, invoiceForm(buyer.ID, map[string]any{"draft": true, "contact_id": nil})).AssertRedirect(path)
	got := stored[models.Invoice](t, client, draft.ID)
	assertID(t, "contact_id", got.ContactID, nil)
	if got.Client.V.Name != "" {
		t.Fatalf("client = %q, want none", got.Client.V.Name)
	}

	issuedInv := issue(t, client, invoiceForm(buyer.ID, nil))
	issuedPath := "/invoices/" + itoa(issuedInv.ID)
	submit(t, client.From(issuedPath+"/edit"), http.MethodPut, issuedPath, invoiceForm(buyer.ID, map[string]any{"contact_id": nil})).AssertRedirectBackWithErrors("contact_id")
	assertID(t, "contact_id", stored[models.Invoice](t, client, issuedInv.ID).ContactID, buyer.ID)
}

func TestClearingADraftEstimatesContactSavesIt(t *testing.T) {
	client, _ := ownerClient(t)
	buyer := asseco(t, client)
	foreign := addContact(t, stranger(client), map[string]any{"name": "Cizí klient"})
	draft := offer(t, client, estimateForm(buyer.ID, map[string]any{"draft": true}))
	path := "/estimates/" + itoa(draft.ID)

	submit(t, client, http.MethodPut, path, without(estimateForm(buyer.ID, map[string]any{"draft": true}), "contact_id")).AssertRedirect(path)
	assertID(t, "contact_id", stored[models.Estimate](t, client, draft.ID).ContactID, buyer.ID)

	submit(t, client.From(path+"/edit"), http.MethodPut, path, estimateForm(foreign.ID, map[string]any{"draft": true})).AssertRedirectBackWithErrors("contact_id")
	submit(t, client.From(path+"/edit"), http.MethodPut, path, estimateForm(buyer.ID, map[string]any{"draft": false, "contact_id": nil})).AssertRedirectBackWithErrors("contact_id")
	assertID(t, "contact_id", stored[models.Estimate](t, client, draft.ID).ContactID, buyer.ID)

	submit(t, client, http.MethodPut, path, estimateForm(buyer.ID, map[string]any{"draft": true, "contact_id": nil})).AssertRedirect(path)
	got := stored[models.Estimate](t, client, draft.ID)
	assertID(t, "contact_id", got.ContactID, nil)
	if got.Client.V.Name != "" {
		t.Fatalf("client = %q, want none", got.Client.V.Name)
	}
}
