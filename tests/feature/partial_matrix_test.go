package feature_test

import (
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
)

func TestPartialUpdateMatrix(t *testing.T) {
	s := newInvAPISession(t)
	c := s.contact("Buyer")
	for _, tc := range []struct {
		resource string
		form     map[string]any
		fields   map[string]any
	}{
		{"contacts", map[string]any{"name": "Supplier", "has_delivery_address": true}, map[string]any{
			"email":                            "a@example.test",
			"email_copy":                       "b@example.test",
			"full_name":                        "Kate",
			"phone":                            "12345",
			"web":                              "https://example.test",
			"street":                           "Oak",
			"city":                             "Brno",
			"zip":                              "12345",
			"registration_no":                  "12345678",
			"local_tax_id":                     "1234",
			"payment_reference":                "4242",
			"due":                              float64(25),
			"currency":                         "EUR",
			"language":                         "en",
			"bank_account":                     "123456/0100",
			"swift_bic":                        "KOMBCZPP",
			"delivery_name":                    "Sam",
			"delivery_street":                  "Oak",
			"delivery_city":                    "Brno",
			"delivery_zip":                     "12345",
			"delivery_country":                 "SK",
			"custom_id":                        "external",
			"private_note":                     "note",
			"custom_email_text":                "Custom",
			"proforma_email_text":              "Offer",
			"due_date_reminder_email_text":     "Due",
			"overdue_email_text":               "Late",
			"invoice_from_proforma_email_text": "Final",
			"thank_you_email_text":             "Thanks",
			"custom_estimate_email_text":       "Quote",
			"pdf_attachments":                  false,
			"estimate_pdf_attachments":         true,
			"overdue_reminders":                false}},
		{"invoices", invoiceForm(c.ID, nil), map[string]any{"order_number": "42", "private_note": "Internal", "note": "Customer", "footer_note": "Footer", "custom_id": "ext1"}},
		{"estimates", estimateForm(c.ID, nil), map[string]any{"order_number": "42", "private_note": "Internal", "note": "Customer", "footer_note": "Footer", "custom_id": "ext2"}},
		{"expenses", expenseForm(c.ID, nil), map[string]any{"original_number": "123",
			"payment_reference":   "4242",
			"private_note":        "Internal",
			"description":         "Office",
			"bank_account_number": "123456/0100",
			"swift_bic":           "KOMBCZPP",
			"custom_id":           "ext3"}},
		{"generators", recurringForm(c.ID, map[string]any{"start_on": "2027-01-03"}), map[string]any{"order_number": "42", "note": "Customer", "footer_note": "Footer", "end_on": "2027-10-07"}},
		{"expense-generators", expenseGeneratorForm(c.ID, map[string]any{"start_on": "2027-01-03"}), map[string]any{"payment_reference": "4242",
			"description":         "Office",
			"bank_account_number": "123456/0100",
			"swift_bic":           "KOMBCZPP",
			"end_on":              "2027-10-07"}},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			s.guest.Travel(time.Minute)
			maps.Copy(tc.form, tc.fields)
			list := s.base + "/" + tc.resource
			id := invCreatedID(s.api.PostJSON(list, tc.form).AssertCreated())
			path := list + "/" + itoa(id)
			read := func() map[string]any { return s.api.Get(path).AssertOK().JSON[map[string]any]() }
			before := read()
			for _, field := range slices.Sorted(maps.Keys(tc.fields)) {
				t.Run(field, func(t *testing.T) {
					if !reflect.DeepEqual(before[field], tc.fields[field]) {
						t.Fatalf("fixture got %v want %v", before[field], tc.fields[field])
					}
					for _, value := range []any{nil, before[field], "   ", before[field]} {
						s.api.PatchJSON(path, map[string]any{field: value}).AssertOK()
						after := read()
						for key, want := range before {
							if key == "updated_at" {
								continue
							}
							if key == field && (value == nil || value == "   ") {
								want = nil
							}
							if got := after[key]; !reflect.DeepEqual(got, want) {
								t.Errorf("patch %s=%v changed %s to %v, want %v", field, value, key, got, want)
							}
						}
					}
				})
			}
		})
	}
}

func TestPartialUpdateKeepsReverseChargeAfterVATChange(t *testing.T) {
	s := newInvAPISession(t)
	becomeVatPayer(t, s.web)
	supplier := s.contact("Supplier")
	list := s.base + "/expenses"
	form := expenseForm(supplier.ID, map[string]any{"transferred_tax_liability": true, "lines": []any{line("Construction", "1", "1000", "21")}})
	id := invCreatedID(s.api.PostJSON(list, form).AssertCreated().AssertJSONPath("total", "1000.00").AssertJSONPath("transferred_tax_liability", true))
	path := list + "/" + itoa(id)
	saveCompany(t, s.web, map[string]any{"vat_mode": "non_vat_payer", "vat_no": nil})
	s.api.PatchJSON(path, map[string]any{"private_note": "Filed"}).AssertOK()
	s.api.Get(path).AssertOK().AssertJSONPath("private_note", "Filed").AssertJSONPath("total", "1000.00").AssertJSONPath("transferred_tax_liability", true)
}

func TestPartialUpdateCanDetachEstimateFromDeal(t *testing.T) {
	s := newInvAPISession(t)
	buyer := s.contact("Buyer")
	flow := newDealFlow(t, s.web, "Sales")
	deal := openDeal(t, s.web, map[string]any{"contact_id": buyer.ID, "name": "Project", "deal_flow_id": flow})
	list := s.base + "/estimates"
	id := invCreatedID(s.api.PostJSON(list, estimateForm(buyer.ID, map[string]any{"deal_id": deal.ID})).AssertCreated())
	path := list + "/" + itoa(id)
	s.api.PatchJSON(path, map[string]any{"private_note": "Reviewed"}).AssertOK()
	s.guest.AssertDatabaseHas("estimates", db.Values{"id": id, "deal_id": deal.ID})
	s.api.PatchJSON(path, map[string]any{"deal_id": nil}).AssertOK()
	s.guest.AssertDatabaseHas("estimates", db.Values{"id": id, "deal_id": nil, "contact_id": buyer.ID})
}

func TestPartialUpdateKeepsRecordedPartyAfterContactRename(t *testing.T) {
	for _, tc := range []struct {
		resource, party string
		form            func(int64, map[string]any) map[string]any
	}{
		{"invoices", "client", invoiceForm},
		{"estimates", "client", estimateForm},
		{"expenses", "supplier", expenseForm},
	} {
		t.Run(tc.resource, func(t *testing.T) {
			s := newInvAPISession(t)
			contact := s.contact("Original")
			list := s.base + "/" + tc.resource
			id := invCreatedID(s.api.PostJSON(list, tc.form(contact.ID, nil)).AssertCreated().AssertJSONPath(tc.party+".name", "Original"))
			path := list + "/" + itoa(id)
			s.api.PatchJSON(s.base+"/contacts/"+itoa(contact.ID), map[string]any{"name": "Renamed"}).AssertOK().AssertJSONPath("name", "Renamed")
			s.api.Get(path).AssertOK().AssertJSONPath(tc.party+".name", "Original")
			s.api.PatchJSON(path, map[string]any{"private_note": "Filed"}).AssertOK()
			s.api.Get(path).AssertOK().AssertJSONPath("private_note", "Filed").AssertJSONPath(tc.party+".name", "Original")
		})
	}
}
