package actions

import (
	"context"
	"encoding/xml"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/invopop/gobl/pay"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/emails"
	"app/support/registries"
	"app/support/spreadsheet"
	"app/support/statements"
)

const importMaxKilobytes = 5 << 10

type CsvSeparator string

const (
	SeparatorComma     CsvSeparator = "comma"
	SeparatorSemicolon CsvSeparator = "semicolon"
)

var CsvSeparators = []CsvSeparator{SeparatorComma, SeparatorSemicolon}

func (s CsvSeparator) rune() rune {
	if s == SeparatorSemicolon {
		return ';'
	}
	return ','
}

var ContactCsvColumns = []string{
	"name", "street", "city", "zip", "country", "registration_no", "vat_no", "identities", "bank_account", "iban", "web", "payment_reference",
	"full_name", "phone", "email", "email_copy", "private_note", "type", "due", "currency", "language",
}

var (
	errImportUnreadable = apierr.BadRequest("IMPORT_UNREADABLE", "The file is not a CSV").On("file")
	countryCode         = regexp.MustCompile(`^[A-Z]{2}$`)
	currencyCode        = regexp.MustCompile(`^[A-Z]{3}$`)
	digits              = regexp.MustCompile(`^\d+$`)
	emailAddress        = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

type ImportForm struct {
	File      *web.Upload  `json:"file"`
	Separator CsvSeparator `json:"separator,omitempty"`
}

func (f *ImportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.File, rule.Extensions("csv", "txt"), rule.Max(importMaxKilobytes)),
		rule.Field(&f.Separator, rule.In(CsvSeparators...)),
	)
}

type ImportError struct {
	Row   int    `json:"row"`
	Field string `json:"field"`
	Code  string `json:"code"`
}

type ImportResult struct {
	Created int           `json:"created"`
	Updated int           `json:"updated"`
	Errors  []ImportError `json:"errors"`
}

func readImport(f ImportForm) ([]string, []spreadsheet.Record, error) {
	file, err := f.File.Open()
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()
	content, err := io.ReadAll(file)
	if err != nil {
		return nil, nil, err
	}
	keys, records, err := spreadsheet.ReadCSV(statements.Decode(content), f.Separator.rune())
	if err != nil {
		return nil, nil, errImportUnreadable
	}
	return keys, records, nil
}

type importRow struct {
	row    int
	errors *[]ImportError
}

func (r importRow) fail(field, code string) {
	*r.errors = append(*r.errors, ImportError{Row: r.row, Field: field, Code: code})
}

func orNil(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func ImportContacts(ctx context.Context, accountID int64, f ImportForm) (ImportResult, error) {
	keys, records, err := readImport(f)
	if err != nil {
		return ImportResult{}, err
	}
	if !slices.Contains(keys, "name") {
		return ImportResult{Errors: []ImportError{{Row: 1, Field: "name", Code: "missing_column"}}}, nil
	}
	if len(records) == 0 {
		return ImportResult{Errors: []ImportError{{Row: 2, Field: "name", Code: "empty"}}}, nil
	}
	errors := []ImportError{}
	rows := make([]db.Values, 0, len(records))
	for i, rec := range records {
		rows = append(rows, contactValues(ctx, currentCountry(ctx), rec, importRow{row: i + 2, errors: &errors}))
	}
	if len(errors) > 0 {
		return ImportResult{Errors: errors}, nil
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		for _, values := range rows {
			values["account_id"], values["created_at"], values["updated_at"] = accountID, now, now
			id, err := db.Table("contacts").InsertGetID(ctx, values)
			if err != nil {
				return err
			}
			if err := LogEvent(ctx, accountID, models.EventContactCreated, EventRefs{ContactID: &id}); err != nil {
				return err
			}
		}
		return nil
	})
	return ImportResult{Created: len(rows), Errors: []ImportError{}}, err
}

func contactValues(ctx context.Context, defaultCountry string, rec spreadsheet.Record, r importRow) db.Values {
	values := db.Values{}
	for _, column := range []string{
		"street", "city", "zip", "vat_no", "bank_account", "iban", "web", "payment_reference", "full_name", "phone",
		"email", "private_note",
	} {
		values[column] = orNil(rec[column])
	}
	name := rec["name"]
	if name == "" {
		r.fail("name", "required")
	}
	if reference := rec["payment_reference"]; reference != "" && !documents.Registry().Profile(defaultCountry).PaymentReference.Accepts(reference) {
		r.fail("payment_reference", "invalid")
	}
	values["name"] = name

	kind := models.ContactType(strings.ToLower(rec["type"]))
	if kind == "" {
		kind = models.ContactCustomer
	} else if !slices.Contains(models.ContactTypes, kind) {
		r.fail("type", "invalid")
	}
	values["type"] = kind

	values["due"] = nil
	if due := rec["due"]; due != "" {
		if n, err := strconv.Atoi(due); err != nil || !digits.MatchString(due) {
			r.fail("due", "not_a_number")
		} else {
			values["due"] = n
		}
	}

	country := strings.ToUpper(rec["country"])
	if country == "" {
		country = defaultCountry
	} else if !countryCode.MatchString(country) {
		r.fail("country", "invalid")
	}
	values["country"] = country
	ids, ok := parseIdentities(rec["identities"])
	if !ok || checkIdentities(ctx, country, ids) != nil {
		r.fail("identities", "invalid")
	}
	if registration := rec["registration_no"]; registration != "" {
		ids = WithRegistration(country, ids, registration)
	}
	values["identities"] = db.NewJSON(NormalizedIdentities(country, ids))
	if iban := strings.Join(strings.Fields(rec["iban"]), ""); iban != "" && !pay.IsIBAN.Check(strings.ToUpper(iban)) {
		r.fail("iban", "invalid")
	}
	if vatNo := rec["vat_no"]; vatNo != "" {
		if _, err := registries.ParseVatNo(country, vatNo); err != nil {
			r.fail("vat_no", "invalid")
		}
	}

	currency := strings.ToUpper(rec["currency"])
	if currency != "" && !currencyCode.MatchString(currency) {
		r.fail("currency", "invalid")
	}
	values["currency"] = orNil(currency)

	language := strings.ToLower(rec["language"])
	if language != "" && !slices.Contains(models.Languages, models.Language(language)) {
		r.fail("language", "invalid")
	}
	values["language"] = orNil(language)

	if email := rec["email"]; email != "" && !emailAddress.MatchString(email) {
		r.fail("email", "invalid")
	}
	copies, err := emails.ParseAddresses(rec["email_copy"], emails.MaxCopies)
	switch {
	case err == emails.ErrTooManyAddresses:
		r.fail("email_copy", "too_many")
	case err != nil:
		r.fail("email_copy", "invalid")
	}
	values["email_copy"] = orNil(strings.Join(copies, ", "))
	return values
}

func contactsOf(ctx context.Context, accountID int64) ([]models.Contact, error) {
	return model.Query[models.Contact]().WhereEq("account_id", accountID).OrderByRaw("lower(name)").OrderBy("id").Get(ctx)
}

type ContactExportFormat string

var errContactExportFormat = apierr.NotFound("CONTACT_EXPORT_FORMAT_NOT_FOUND", "There is no such export format")

const (
	ContactExportCSV   ContactExportFormat = "csv"
	ContactExportXML   ContactExportFormat = "xml"
	ContactExportVCard ContactExportFormat = "vcf"
)

var ContactExportFormats = []ContactExportFormat{ContactExportCSV, ContactExportXML, ContactExportVCard}

type ContactExport struct {
	FileName    string
	ContentType string
	Data        []byte
}

func ContactExportOf(ctx context.Context, accountID int64, format ContactExportFormat) (ContactExport, error) {
	var write func(context.Context, int64) ([]byte, error)
	var contentType string
	switch format {
	case ContactExportCSV:
		write, contentType = ContactsCSV, "text/csv; charset=utf-8"
	case ContactExportXML:
		write, contentType = ContactsXML, "application/xml; charset=utf-8"
	case ContactExportVCard:
		write, contentType = ContactsVCards, "text/vcard; charset=utf-8"
	default:
		return ContactExport{}, errContactExportFormat
	}
	ctx, err := withPersonalLanguage(ctx)
	if err != nil {
		return ContactExport{}, err
	}
	data, err := write(ctx, accountID)
	return ContactExport{FileName: lang.Get(ctx, "exports.contacts.file") + "." + string(format), ContentType: contentType, Data: data}, err
}

func ContactsCSV(ctx context.Context, accountID int64) ([]byte, error) {
	list, err := contactsOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	rows := [][]string{ContactCsvColumns}
	for _, c := range list {
		due := ""
		if c.Due != nil {
			due = strconv.Itoa(*c.Due)
		}
		language := ""
		if c.Language != nil {
			language = string(*c.Language)
		}
		rows = append(rows, []string{
			c.Name, ValueOr(c.Street, ""), ValueOr(c.City, ""), ValueOr(c.Zip, ""), c.Country, RegistrationCode(c.Identities.V), ValueOr(c.VatNo, ""), formatIdentities(otherIdentities(c.Identities.V)),
			ValueOr(c.BankAccount, ""), ValueOr(c.IBAN, ""), ValueOr(c.Web, ""), ValueOr(c.PaymentReference, ""), ValueOr(c.FullName, ""), ValueOr(c.Phone, ""),
			ValueOr(c.Email, ""), ValueOr(c.EmailCopy, ""), ValueOr(c.PrivateNote, ""), string(c.Type), due, ValueOr(c.Currency, ""), language,
		})
	}
	return spreadsheet.PlainCSV(rows), nil
}

type xmlField struct {
	XMLName xml.Name
	Type    string `xml:"type,attr,omitempty"`
	Nil     string `xml:"nil,attr,omitempty"`
	Value   string `xml:",chardata"`
}

func field(name string, value *string, kind string) xmlField {
	if value == nil {
		return xmlField{XMLName: xml.Name{Local: name}, Nil: "true"}
	}
	return xmlField{XMLName: xml.Name{Local: name}, Type: kind, Value: *value}
}

func xmlText(name string, value *string) xmlField { return field(name, value, "") }

func boolField(name string, value bool) xmlField {
	v := strconv.FormatBool(value)
	return field(name, &v, "boolean")
}

func ContactsXML(ctx context.Context, accountID int64) ([]byte, error) {
	list, err := contactsOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	type subject struct {
		Fields []xmlField
	}
	doc := struct {
		XMLName  xml.Name  `xml:"subjects"`
		Type     string    `xml:"type,attr"`
		Subjects []subject `xml:"subject"`
	}{Type: "array"}
	optionalBool := func(name string, v *bool) xmlField { return boolField(name, v == nil || *v) }
	for _, c := range list {
		id := strconv.FormatInt(c.ID, 10)
		var due *string
		if c.Due != nil {
			due = new(strconv.Itoa(*c.Due))
		}
		var language *string
		if c.Language != nil {
			language = new(string(*c.Language))
		}
		created, updated := c.CreatedAt.UTC().Format(time.RFC3339), c.UpdatedAt.UTC().Format(time.RFC3339)
		doc.Subjects = append(doc.Subjects, subject{Fields: []xmlField{
			field("id", &id, "integer"), xmlText("name", &c.Name), xmlText("full_name", c.FullName), xmlText("email", c.Email),
			xmlText("email_copy", c.EmailCopy), xmlText("phone", c.Phone), xmlText("web", c.Web), xmlText("street", c.Street), xmlText("city", c.City),
			xmlText("country", &c.Country), xmlText("zip", c.Zip), field("due", due, "integer"), xmlText("currency", c.Currency),
			xmlText("language", language), xmlText("private_note", c.PrivateNote), xmlText("registration_no", orNil(RegistrationCode(c.Identities.V))),
			xmlText("vat_no", c.VatNo), xmlText("identities", orNil(formatIdentities(otherIdentities(c.Identities.V)))), xmlText("bank_account", c.BankAccount), xmlText("iban", c.IBAN),
			xmlText("swift_bic", c.SwiftBIC), xmlText("payment_reference", c.PaymentReference),
			boolField("customer", c.Type != models.ContactSupplier), boolField("supplier", c.Type != models.ContactCustomer),
			optionalBool("enabled_reminders", c.DueReminders), optionalBool("enabled_pdf_attachments", c.PdfAttachments),
			optionalBool("enabled_estimate_pdf_attachments", c.EstimatePdfAttachments),
			xmlText("custom_email_text", c.CustomEmailText), xmlText("proforma_email_text", c.ProformaEmailText),
			xmlText("overdue_email_text", c.OverdueEmailText), xmlText("thank_you_email_text", c.ThankYouEmailText),
			xmlText("invoice_from_proforma_email_text", c.InvoiceFromProformaEmailText),
			field("created_at", &created, "dateTime"), field("updated_at", &updated, "dateTime"),
		}})
	}
	return xmlDocument(doc)
}

func ContactsVCards(ctx context.Context, accountID int64) ([]byte, error) {
	list, err := contactsOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	for _, c := range list {
		b.WriteString(ContactVCard(c))
	}
	return []byte(b.String()), nil
}

func ContactVCard(c models.Contact) string {
	var b strings.Builder
	line := func(k, v string) {
		if v != "" {
			b.WriteString(k + ":" + vcardEscape(v) + "\r\n")
		}
	}
	b.WriteString("BEGIN:VCARD\r\nVERSION:3.0\r\n")
	line("FN", c.Name)
	line("ORG", c.Name)
	line("EMAIL;TYPE=WORK", ValueOr(c.Email, ""))
	line("TEL;TYPE=WORK", ValueOr(c.Phone, ""))
	line("URL", ValueOr(c.Web, ""))
	if c.Street != nil || c.City != nil || c.Zip != nil {
		b.WriteString("ADR;TYPE=WORK:;;" + vcardEscape(ValueOr(c.Street, "")) + ";" + vcardEscape(ValueOr(c.City, "")) + ";;" +
			vcardEscape(ValueOr(c.Zip, "")) + ";" + vcardEscape(c.Country) + "\r\n")
	}
	line("NOTE", ValueOr(c.PrivateNote, ""))
	b.WriteString("END:VCARD\r\n")
	return b.String()
}

func vcardEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, ",", `\,`, ";", `\;`, "\n", `\n`).Replace(s)
}
