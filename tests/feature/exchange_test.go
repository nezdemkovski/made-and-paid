package feature_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
)

type importError struct {
	Row   int    `json:"row"`
	Field string `json:"field"`
	Code  string `json:"code"`
}

type contactImportError struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

func importCsv(client *laraveltest.Client, page, path, separator, content string) *webtest.Response {
	return client.From(page).Upload(path, url.Values{"separator": {separator}}, webtest.File{Field: "file", Name: "data.csv", Content: []byte(content)})
}

func assertImportErrors(t *testing.T, res *webtest.Response, want ...importError) {
	t.Helper()
	assertFlashedError(res, "IMPORT_INVALID")
	got := res.Flash[[]importError]("importErrors")
	if len(got) != len(want) {
		t.Fatalf("import errors %+v, want %+v", got, want)
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("missing %+v in %+v", w, got)
		}
	}
}

func assertContactImportErrors(t *testing.T, res *webtest.Response, want ...contactImportError) {
	t.Helper()
	assertFlashedError(res, "IMPORT_INVALID")
	if got := res.Flash[[]contactImportError]("contactImportErrors"); !slices.Equal(got, want) {
		t.Fatalf("import errors %+v, want %+v", got, want)
	}
}

func TestContactsAreImportedFromASemicolonCsv(t *testing.T) {
	client, _ := ownerClient(t)
	client.Get("/contact-imports/create").AssertOK().AssertInertia("ContactImports/Create").
		AssertProp("columns.0", "name").AssertProp("separators", []any{"comma", "semicolon"})

	importCsv(client, "/contact-imports/create", "/contact-imports", "semicolon",
		"name;city;type;due;email_copy;language\nImport Alfa;Brno;supplier;30;x@y.cz, z@y.cz;cs\n\"Import; Beta\";\"Ostrava\";;;;\n").
		AssertRedirect("/contacts").AssertFlash("toast.code", "CONTACTS_IMPORTED").AssertFlash("toast.params.count", 2)

	client.AssertDatabaseHas("contacts", db.Values{"name": "Import Alfa", "city": "Brno", "type": "supplier", "due": 30, "email_copy": "x@y.cz, z@y.cz", "language": "cs", "country": "CZ"})
	client.AssertDatabaseHas("contacts", db.Values{"name": "Import; Beta", "type": "customer", "due": nil})
	client.AssertDatabaseCount("events", 2)
}

func TestAContactImportWithErrorsImportsNothing(t *testing.T) {
	client, _ := ownerClient(t)
	res := importCsv(client, "/contact-imports/create", "/contact-imports", "comma",
		"name,type,email,currency,vat_no,iban\nImport OK,customer,,,CZ24680133,CZ65 0800 0000 1920 0014 5399\n,customer,,,,\nImport Z,nobody,bad,EURO,CZ12345678,CZ6508000000192000145398\n").
		AssertRedirect("/contact-imports/create").AssertInertia("ContactImports/Create")
	assertContactImportErrors(t, res,
		contactImportError{3, "name", "The name field is required."},
		contactImportError{4, "type", "The selected type is invalid."},
		contactImportError{4, "email", "The email field must be a valid email address."},
		contactImportError{4, "vat_no", "The vat no is not a valid VAT number."},
		contactImportError{4, "currency", "The currency is not a known currency."},
		contactImportError{4, "iban", "The iban is not a valid IBAN."})

	res = importCsv(client, "/contact-imports/create", "/contact-imports", "semicolon",
		"name;country;due;language;email_copy\nCompany;DE;14;en;a@example.test\nBad;USA;net30;xx;invalid\nToo many;;;;a@example.test,b@example.test,c@example.test,d@example.test\nLocal code;ČR;;;\n")
	assertContactImportErrors(t, res,
		contactImportError{3, "email_copy", "The email copy must be email addresses separated by commas."},
		contactImportError{3, "country", "The country field format is invalid."},
		contactImportError{3, "due", "The due field must be an integer."},
		contactImportError{3, "language", "The selected language is invalid."},
		contactImportError{4, "email_copy", "The email copy may contain up to three email addresses."},
		contactImportError{5, "country", "The country field format is invalid."})
	client.AssertDatabaseCount("contacts", 0)

	assertContactImportErrors(t, importCsv(client, "/contact-imports/create", "/contact-imports", "comma", "city\nBrno\n"),
		contactImportError{1, "name", "The column is missing from the header."})
	assertContactImportErrors(t, importCsv(client, "/contact-imports/create", "/contact-imports", "comma", "name\n"),
		contactImportError{2, "name", "The file has no contacts."})
}

func TestAContactImportAppliesTheFormsLimitsInTheReadersLanguage(t *testing.T) {
	client, _ := ownerClient(t)
	client = client.WithHeader("X-Interface-Language", "cs")
	columns := []string{"name", "due", "currency", "identities", "registration_no"}
	valid := []string{strings.Repeat("a", 255), "365", "eur", "", strings.Repeat("1", 255)}
	for column, bad := range map[string]struct{ field, value, message string }{
		"name":            {"name", strings.Repeat("a", 256), "Pole název smí mít nejvýše 255 znaků."},
		"due":             {"due", "366", "Pole splatnost smí být nejvýše 365."},
		"currency":        {"currency", "XYZ", "V poli měna vyberte platnou měnu."},
		"identities":      {"identities", "24680133", "Pole identifikátory má neplatný formát."},
		"registration_no": {"identities", strings.Repeat("1", 256), "Identifikátor může mít nejvýše 255 znaků."},
	} {
		row := slices.Clone(valid)
		row[slices.Index(columns, column)] = bad.value
		res := importCsv(client, "/contact-imports/create", "/contact-imports", "comma", strings.Join(columns, ",")+"\n"+strings.Join(valid, ",")+"\n"+strings.Join(row, ",")+"\n")
		assertContactImportErrors(t, res, contactImportError{3, bad.field, bad.message})
	}
	client.AssertDatabaseCount("contacts", 0)

	importCsv(client, "/contact-imports/create", "/contact-imports", "comma", strings.Join(columns, ",")+"\n"+strings.Join(valid, ",")+"\n").AssertRedirect("/contacts")
	client.AssertDatabaseHas("contacts", db.Values{"name": valid[0], "due": 365, "currency": "EUR"})
}

func TestAContactImportNormalizesCase(t *testing.T) {
	client, _ := ownerClient(t)
	importCsv(client, "/contact-imports/create", "/contact-imports", "comma",
		"name,type,country,vat_no,currency,language,iban\nAlfa,Supplier,sk,sk2020317068,eur,EN,cz65 0800 0000 1920 0014 5399\n").AssertRedirect("/contacts")
	client.AssertDatabaseHas("contacts", db.Values{"name": "Alfa", "type": "supplier", "country": "SK", "vat_no": "SK2020317068", "currency": "EUR", "language": "en", "iban": "CZ65 0800 0000 1920 0014 5399"})
}

func TestContactsExportAsCsvXmlAndVcards(t *testing.T) {
	client, _ := ownerClient(t)
	preferCzechNotices(t, client)
	addContact(t, client, map[string]any{"name": "Export, s.r.o.", "street": "Testovací 1", "city": "Praha", "email": "info@export.cz", "due": 14, "language": "en"})

	csv := client.Get("/contact-exports/csv").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="kontakty.csv"`).Body
	lines := strings.Split(csv, "\n")
	if len(lines) != 3 || lines[0] != "name,street,city,zip,country,registration_no,vat_no,identities,bank_account,iban,web,payment_reference,full_name,phone,email,email_copy,private_note,type,due,currency,language" ||
		!strings.HasPrefix(lines[1], `"Export, s.r.o.",Testovací 1,Praha,,CZ`) {
		t.Fatalf("csv %q", csv)
	}
	xml := client.Get("/contact-exports/xml").AssertOK().Body
	assertContains(t, xml, `<subjects type="array">`, "<name>Export, s.r.o.</name>", `<zip nil="true"></zip>`, `<customer type="boolean">true</customer>`,
		`<supplier type="boolean">false</supplier>`, `<id type="integer">`, `<due type="integer">14</due>`, `<language>en</language>`)
	vcf := client.Get("/contact-exports/vcf").AssertOK().AssertHeader("Content-Type", "text/vcard; charset=utf-8").Body
	assertContains(t, vcf, "BEGIN:VCARD", `ORG:Export\, s.r.o.`, "EMAIL;TYPE=WORK:info@export.cz")

	if other := stranger(client).Get("/contact-exports/csv").AssertOK().Body; strings.Contains(other, "Export") {
		t.Fatal("another account's contacts are exported")
	}
}

func TestTheStockIsExportedAsCsvAndAsAStocktake(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	item := addStock(t, client, "SKU-7", map[string]any{"quantity": "7"})
	submit(t, client, http.MethodPost, "/inventory-items", map[string]any{"kind": "price_list", "name": "Konzultace", "retail_price": "1500.50", "unit_name": "h"})
	client.TravelTo(day(t, "2026-12-10"))
	moveStock(t, client, item.ID, map[string]any{"direction": "out", "quantity": "2", "moved_on": "2026-12-10"})

	client.Get("/inventory-export").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="inventory.csv"`)
	client.Get("/inventory-stocktake").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="stocktake-2026-12-10.xlsx"`)
	preferCzechNotices(t, client)
	csv := client.Get("/inventory-export?filter=stock_items").AssertOK().AssertHeader("Content-Disposition", `attachment; filename="sklad.csv"`).Body
	lines := strings.Split(csv, "\n")
	if lines[0] != "name,sku,article_number,article_number_type,quantity,unit_name,min_quantity,max_quantity,native_purchase_price,native_retail_price,supply_type,suggest_for,allow_below_zero" ||
		!strings.Contains(csv, "SKU-7,,ian,5,ks,,,100,200,goods,both,false") || strings.Contains(csv, "Konzultace") {
		t.Fatalf("csv %q", csv)
	}
	if prices := client.Get("/inventory-export?filter=price_list").AssertOK().Body; !strings.Contains(prices, "Konzultace") || strings.Contains(prices, "SKU-7") {
		t.Fatalf("price list %q", prices)
	}
	if all := client.Get("/inventory-export").AssertOK().Body; !strings.Contains(all, "Konzultace,,,ian,,h,,,,1500.5,") {
		t.Fatalf("all %q", all)
	}

	sheet := zipped(t, client.Get("/inventory-stocktake?date=2026-12-05").AssertOK().
		AssertHeader("Content-Disposition", `attachment; filename="inventura-2026-12-05.xlsx"`).Body)
	assertContains(t, sheet["xl/workbook.xml"], `<sheet name="Inventura 2026-12-05"`)
	assertContains(t, sheet["xl/worksheets/sheet1.xml"], "SKU-7", "<v>7</v>")
	assertContains(t, zipped(t, client.Get("/inventory-stocktake").AssertOK().Body)["xl/worksheets/sheet1.xml"], "<v>5</v>")
}

func TestACountedStockIsImportedAsCorrectingMoves(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	item := addStock(t, client, "SKU-7", map[string]any{"quantity": "7"})
	client.Get("/inventory-imports/create").AssertOK().AssertInertia("InventoryImports/Create").AssertProp("columns.4", "quantity").
		AssertProp("exportFilters", []any{"all", "price_list", "stock_items"})

	importCsv(client, "/inventory-imports/create", "/inventory-imports", "comma",
		"name,sku,quantity,native_retail_price,supply_type,article_number,unit_name,min_quantity,max_quantity,allow_below_zero\n,SKU-7,5,,,,,,,\nNová položka,NEW-1,3,99,service,00014,h,1,6,yes\nCeník,,,450,,,,,,\n").
		AssertRedirect("/inventory-items").AssertFlash("toast.code", "INVENTORY_IMPORTED").
		AssertFlash("toast.params.created", 2).AssertFlash("toast.params.updated", 1)

	updated := stockOf(client, item.ID)
	if *updated.Quantity != "5.000" || updated.Moves[0].Quantity != "-2.000" || *updated.Moves[0].PrivateNote != "Stocktake (import)" || updated.Name != "Šroubek SKU-7" {
		t.Fatalf("updated %+v", updated)
	}
	client.AssertDatabaseHas("inventory_items", db.Values{"sku": "NEW-1", "kind": "stock", "name": "Nová položka", "retail_price": "99", "supply_type": "service",
		"article_number": "00014", "unit_name": "h", "min_quantity": "1", "max_quantity": "6", "allow_below_zero": true})
	client.AssertDatabaseHas("inventory_items", db.Values{"name": "Ceník", "kind": "price_list", "retail_price": "450"})
	client.AssertDatabaseHas("inventory_moves", db.Values{"quantity": "3", "opening": true})
}

func TestAnInventoryImportWithErrorsChangesNothing(t *testing.T) {
	client, _ := ownerClient(t)
	addStock(t, client, "SKU-7", map[string]any{"quantity": "7"})
	res := importCsv(client, "/inventory-imports/create", "/inventory-imports", "semicolon",
		"name;sku;quantity;supply_type\nRenamed;SKU-7;x;\nBez SKU;;4;\n;;;\nDvojí;D-1;;goods\nDvojí znovu;D-1;;metal\n")
	assertImportErrors(t, res, importError{2, "quantity", "not_a_number"}, importError{3, "sku", "required"},
		importError{5, "sku", "duplicate"}, importError{5, "supply_type", "invalid"})
	client.AssertDatabaseHas("inventory_items", db.Values{"sku": "SKU-7", "name": "Šroubek SKU-7"})
	client.AssertDatabaseCount("inventory_items", 1)

	refused := importCsv(client, "/inventory-imports/create", "/inventory-imports", "comma", "sku,quantity\nSKU-7,-1\n")
	assertFlashedError(refused, "INVENTORY_BELOW_ZERO")
	client.AssertDatabaseCount("inventory_moves", 1)
}

func TestAnotherAccountsStockIsNeitherExportedNorImportedInto(t *testing.T) {
	client, _ := ownerClient(t)
	item := addStock(t, client, "SKU-7", map[string]any{"quantity": "7"})
	other := stranger(client)
	if csv := other.Get("/inventory-export").AssertOK().Body; strings.Contains(csv, "SKU-7") {
		t.Fatal("another account's stock is exported")
	}
	importCsv(other, "/inventory-imports/create", "/inventory-imports", "comma", "name,sku,quantity\nCizí,SKU-7,1\n").AssertRedirect("/inventory-items")
	if q := stockOf(client, item.ID).Quantity; *q != "7.000" {
		t.Fatalf("the stock is %s", *q)
	}
	client.AssertDatabaseHas("inventory_items", db.Values{"sku": "SKU-7", "name": "Cizí", "account_id": accountOf(t, other)})
}

func accountOf(t *testing.T, client *laraveltest.Client) int64 {
	t.Helper()
	page := client.Get("/dashboard").AssertOK()
	return int64(page.Prop[float64]("account.id"))
}

func TestImportedContactsDefaultToTheCompanyCountry(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	importCsv(client, "/contact-imports/create", "/contact-imports", "semicolon", "name;country\nLocal;\nForeign;CZ\n").AssertRedirect("/contacts")
	client.AssertDatabaseHas("contacts", db.Values{"account_id": account.ID, "name": "Local", "country": "DE"})
	client.AssertDatabaseHas("contacts", db.Values{"account_id": account.ID, "name": "Foreign", "country": "CZ"})
}

func TestContactCSVPreservesEveryIdentifierOfTheContactsCountry(t *testing.T) {
	client, _ := ownerClient(t)
	addContact(t, client, map[string]any{"name": "Supplier", "country": "SK", "identities": []map[string]any{{"type": "sk-ico", "code": "12345678"}, {"type": "sk-dic", "code": "001238"}}})
	csv := client.Get("/contact-exports/csv").AssertOK().Body
	assertContains(t, csv, ",SK,12345678,,sk-dic=001238,")
	dest, account := strangerWithAccount(client)
	importCsv(dest, "/contact-imports/create", "/contact-imports", "comma", csv).AssertRedirect("/contacts")
	dest.AssertDatabaseHas("contacts", db.Values{"account_id": account.ID, "identities": db.NewJSON(models.Identities{{Type: "sk-ico", Code: "12345678"}, {Type: "sk-dic", Code: "001238"}})})

	assertContactImportErrors(t, importCsv(dest, "/contact-imports/create", "/contact-imports", "comma", "name,country,identities\nWrong,SK,cz-ico=12345678\nWrong,SK,sk-dic=1;sk-dic=2\n"),
		contactImportError{2, "identities", "Choose an identifier used in this country."}, contactImportError{3, "identities", "Enter each identifier only once."})
	dest.AssertDatabaseMissing("contacts", db.Values{"name": "Wrong"})

	assertContactImportErrors(t, importCsv(dest, "/contact-imports/create", "/contact-imports", "comma", "name,payment_reference\nSlashed,2024/07\n"),
		contactImportError{2, "payment_reference", "The payment reference field format is invalid."})
	dest.AssertDatabaseMissing("contacts", db.Values{"name": "Slashed"})
}
