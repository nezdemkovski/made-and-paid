package actions

import (
	"cmp"
	"context"
	"encoding/xml"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/languages"
	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/spreadsheet"
)

const (
	exportsKeptFor     = 90 * 24 * time.Hour
	exportsFirstYear   = 2010
	MaxExportedRecords = 1000
)

type periodUnit string

const (
	periodYear    periodUnit = "y"
	periodQuarter periodUnit = "q"
	periodMonth   periodUnit = "m"
)

var (
	ErrExportNotFound = apierr.NotFound("EXPORT_NOT_FOUND", "Export not found")
	errExportFormat   = apierr.BadRequest("EXPORT_FORMAT_INVALID", "This format cannot be exported").On("format")
	errExportChanged  = apierr.Conflict("EXPORT_CHANGED", "Documents changed during export. Try again.")
	errExportEmpty    = apierr.BadRequest("EXPORT_EMPTY", "There is nothing to export")
	errNoEInvoice     = apierr.BadRequest("EINVOICE_NONE_CONVERTIBLE", "None of the invoices can become an e-invoice in this format").On("format")
	errExportPeriod   = apierr.BadRequest("EXPORT_PERIOD_INVALID", "Invalid period").On("period")
	exportPeriod      = regexp.MustCompile(`^(\d{1,2})([yqm])$`)
	unsafeFileName    = regexp.MustCompile(`[^\w.-]+`)
)

type IDList []int64

func (l *IDList) UnmarshalText(text []byte) error {
	*l = IDList{}
	for part := range strings.SplitSeq(string(text), ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil && id > 0 && len(*l) < MaxExportedRecords {
			*l = append(*l, id)
		}
	}
	return nil
}

const CustomExportPeriod = "custom"

const AllDocumentTypes models.DocumentType = "all"

type ExportForm struct {
	Kind   models.ExportKind   `json:"kind"`
	Format models.ExportFormat `json:"format"`
	models.ExportFilters
}

func (f *ExportForm) Rules() validation.Rules {
	statuses := strs(models.ExportInvoiceStatuses)
	if f.Kind == models.ExportExpenses {
		statuses = strs(models.ExpenseDisplayStatuses)
	}
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.ExportKinds...)),
		rule.Field(&f.Format, rule.Required, rule.In(knownExportFormats()...)),
		rule.Field(&f.Period, rule.Regex(`^(\d{1,2}[yqm]|custom)$`)),
		rule.Field(&f.Year, rule.Between(models.MinYear, models.MaxYear)),
		rule.Field(&f.DateColumn, rule.In(models.ExportDateColumns...)),
		rule.Field(&f.Statuses, rule.Filled, rule.In(statuses...)),
		rule.Field(&f.IDs, rule.Filled, rule.Max(MaxExportedRecords)),
		rule.Field(&f.InvoiceBundle, rule.Prohibited),
	)
}

type ExportOptions struct {
	Kind        models.ExportKind     `json:"kind"`
	Formats     []models.ExportFormat `json:"formats"`
	Statuses    []string              `json:"statuses"`
	DateColumns []models.DateColumn   `json:"date_columns"`
	Period      string                `json:"period"`
	Year        int                   `json:"year"`
	Years       []int                 `json:"years"`
	ContactID   *int64                `json:"contact_id"`
	EInvoices   []models.ExportFormat `json:"e_invoices"`
}

func exportFormats(ctx context.Context, kind models.ExportKind) []models.ExportFormat {
	formats := slices.Clone(models.ExportFormatsOf[kind])
	if kind == models.ExportInvoices {
		formats = slices.Insert(formats, slices.Index(formats, models.ExportXml), invoiceArchives(ctx)...)
	}
	if _, ok := expenseDocumentFormat(currentCountry(ctx)); ok {
		return formats
	}
	return slices.DeleteFunc(formats, func(f models.ExportFormat) bool { return kind == models.ExportExpenses && f == models.ExportIsdocZip })
}

func ExportOptionsOf(ctx context.Context, kind models.ExportKind) ExportOptions {
	today := models.Today(ctx)
	period, year := defaultExportPeriod(today)
	out := ExportOptions{Kind: kind, Formats: exportFormats(ctx, kind), Statuses: []string{}, DateColumns: []models.DateColumn{}, Period: period, Year: year, EInvoices: []models.ExportFormat{}}
	switch kind {
	case models.ExportInvoices:
		out.EInvoices = append(out.EInvoices, invoiceArchives(ctx)...)
		out.Statuses = strs(models.ExportInvoiceStatuses)
		out.DateColumns = models.ExportDateColumns
	case models.ExportExpenses:
		out.Statuses = strs(models.ExpenseDisplayStatuses)
		out.DateColumns = models.ExportDateColumns
	}
	for y := today.Year; y >= exportsFirstYear; y-- {
		out.Years = append(out.Years, y)
	}
	return out
}

func defaultExportPeriod(today date.Date) (string, int) {
	previous := today.AddMonths(-1)
	return strconv.Itoa(int(previous.Month)) + "m", previous.Year
}

func exportRange(f ExportForm, today date.Date) (date.Date, date.Date, error) {
	if f.Period == CustomExportPeriod || (f.Period == "" && (f.DateFrom != nil || f.DateTo != nil)) {
		from, to := date.Date{Year: 1900, Month: 1, Day: 1}, date.Date{Year: 2999, Month: 12, Day: 31}
		if f.DateFrom != nil {
			from = *f.DateFrom
		}
		if f.DateTo != nil {
			to = *f.DateTo
		}
		return from, to, nil
	}
	period, year := defaultExportPeriod(today)
	if f.Period != "" {
		period, year = f.Period, today.Year
	}
	if f.Year != nil {
		year = *f.Year
	}
	m := exportPeriod.FindStringSubmatch(period)
	if m == nil {
		return date.Date{}, date.Date{}, errExportPeriod
	}
	n, _ := strconv.Atoi(m[1])
	switch unit := periodUnit(m[2]); {
	case unit == periodYear:
		return date.Date{Year: year, Month: 1, Day: 1}, date.Date{Year: year, Month: 12, Day: 31}, nil
	case unit == periodQuarter && n >= 1 && n <= 4:
		from := date.Date{Year: year, Month: time.Month((n-1)*3 + 1), Day: 1}
		return from, from.AddMonths(3).AddDays(-1), nil
	case unit == periodMonth && n >= 1 && n <= 12:
		from := date.Date{Year: year, Month: time.Month(n), Day: 1}
		return from, from.AddMonths(1).AddDays(-1), nil
	}
	return date.Date{}, date.Date{}, errExportPeriod
}

func dateColumnOf(c models.DateColumn) string {
	switch c {
	case models.DatePaid:
		return "paid_on"
	case models.DateTaxable:
		return "taxable_fulfillment_due"
	case models.DateReceived:
		return "received_on"
	case models.DateExpires:
		return "expires_on"
	}
	return "issued_on"
}

type condition struct {
	sql  string
	args []any
}

func anyOf[S ~string](conditions map[S]condition, chosen []string) (string, []any) {
	parts, args := []string{}, []any{}
	for _, c := range chosen {
		if cond, ok := conditions[S(c)]; ok {
			parts = append(parts, "("+cond.sql+")")
			args = append(args, cond.args...)
		}
	}
	if len(parts) == 0 {
		return "", nil
	}
	return "(" + strings.Join(parts, " or ") + ")", args
}

func invoiceStatusesWhere(statuses []string, today date.Date) (string, []any) {
	return anyOf(map[models.DisplayStatus]condition{
		models.DisplayOpen:          {"status = ? and due_on >= ?", []any{models.InvoiceOpen, today}},
		models.DisplaySent:          {"status = ? and due_on >= ?", []any{models.InvoiceSent, today}},
		models.DisplayOverdue:       {overdueInvoiceIn("invoices"), []any{models.InvoiceOpen, models.InvoiceSent, today}},
		models.DisplayPaid:          {"status = ?", []any{models.InvoicePaid}},
		models.DisplayCancelled:     {"status = ?", []any{models.InvoiceCancelled}},
		models.DisplayUncollectible: {"status = ?", []any{models.InvoiceUncollectible}},
	}, statuses)
}

func estimateStatusesWhere(statuses []string, today date.Date) (string, []any) {
	return anyOf(map[models.EstimateDisplayStatus]condition{
		models.EstimateDisplayOpen:     {"status = ? and sent_at is null and expires_on >= ?", []any{models.EstimateOpen, today}},
		models.EstimateDisplaySent:     {"status = ? and sent_at is not null and expires_on >= ?", []any{models.EstimateOpen, today}},
		models.EstimateDisplayExpired:  {"status = ? and expires_on < ?", []any{models.EstimateOpen, today}},
		models.EstimateDisplayOrdered:  {"status = ?", []any{models.EstimateOrdered}},
		models.EstimateDisplayInvoiced: {"status = ?", []any{models.EstimateInvoiced}},
		models.EstimateDisplayRejected: {"status = ?", []any{models.EstimateRejected}},
	}, statuses)
}

func expenseStatusesWhere(statuses []string, today date.Date) (string, []any) {
	return anyOf(map[models.ExpenseDisplayStatus]condition{
		models.ExpenseDisplayOpen:    {"status = ? and (due_on is null or due_on >= ?)", []any{models.ExpenseOpen, today}},
		models.ExpenseDisplayOverdue: {"status = ? and due_on < ?", []any{models.ExpenseOpen, today}},
		models.ExpenseDisplayPaid:    {"status = ?", []any{models.ExpensePaid}},
	}, statuses)
}

func exportedInvoices(accountID int64, f ExportForm, today date.Date) (*model.Builder[models.Invoice], error) {
	q := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereNull("deleted_at").WhereEq("draft", false)
	if len(f.IDs) > 0 {
		return q.WhereIn("id", f.IDs).OrderBy("issued_on").OrderBy("id"), nil
	}
	from, to, err := exportRange(f, today)
	if err != nil {
		return nil, err
	}
	column := dateColumnOf(f.DateColumn)
	q = q.WhereGe(column, from).WhereLe(column, to)
	if f.ContactID != 0 {
		q = q.WhereEq("contact_id", f.ContactID)
	}
	if where, args := invoiceStatusesWhere(f.Statuses, today); where != "" {
		q = q.WhereRaw(where, args...)
	}
	switch f.DocumentType {
	case "", AllDocumentTypes:
	case models.DocumentTypeInvoice:
		q = q.WhereIn("document_type", []models.DocumentType{models.DocumentTypeInvoice, models.DocumentTypeCorrection})
	default:
		q = q.WhereEq("document_type", f.DocumentType)
	}
	return q.OrderBy("issued_on").OrderBy("id"), nil
}

func exportedExpenses(accountID int64, f ExportForm, today date.Date) (*model.Builder[models.Expense], error) {
	q := model.Query[models.Expense]().WhereEq("account_id", accountID).WhereNull("deleted_at").WhereEq("draft", false)
	if len(f.IDs) > 0 {
		return q.WhereIn("id", f.IDs).OrderBy("issued_on").OrderBy("id"), nil
	}
	from, to, err := exportRange(f, today)
	if err != nil {
		return nil, err
	}
	column := dateColumnOf(f.DateColumn)
	q = q.WhereGe(column, from).WhereLe(column, to)
	if f.ContactID != 0 {
		q = q.WhereEq("contact_id", f.ContactID)
	}
	if where, args := expenseStatusesWhere(f.Statuses, today); where != "" {
		q = q.WhereRaw(where, args...)
	}
	return q.OrderBy("issued_on").OrderBy("id"), nil
}

type exportFile struct {
	data         []byte
	write        func(io.Writer) error
	count        int
	omittedCount int
	versions     map[int64]time.Time
	attachments  []models.File
}

func CreateExport(ctx context.Context, accountID int64, createdBy *int64, f ExportForm) (models.Export, error) {
	if !slices.Contains(exportFormats(ctx, f.Kind), f.Format) {
		return models.Export{}, errExportFormat
	}
	ctx, err := withPersonalLanguage(ctx)
	if err != nil {
		return models.Export{}, err
	}
	today := models.Today(ctx)
	out, err := generateExport(ctx, accountID, f, today)
	if err != nil {
		return models.Export{}, err
	}
	e := newExport(ctx, accountID, createdBy, f)
	e.FileName = exportFileName(ctx, f, today)
	return saveExport(ctx, e, out, f.LockExported && f.Kind != models.ExportRecurring)
}

func newExport(ctx context.Context, accountID int64, createdBy *int64, f ExportForm) models.Export {
	return models.Export{
		AccountID: accountID, Kind: f.Kind, Format: f.Format, Filters: db.NewJSON(f.ExportFilters),
		CreatedByID: createdBy, CreatedAt: date.Now(ctx),
	}
}

func generateExport(ctx context.Context, accountID int64, f ExportForm, today date.Date) (exportFile, error) {
	switch f.Kind {
	case models.ExportInvoices:
		return invoicesExport(ctx, accountID, f, today)
	case models.ExportExpenses:
		return expensesExport(ctx, accountID, f, today)
	default:
		return recurringExport(ctx, accountID, f.Format)
	}
}

func publishExport(ctx context.Context, e *models.Export, out exportFile, locked bool, file models.File, src io.Reader) error {
	var pending models.Export
	if e.ID != 0 {
		var err error
		pending, err = model.Query[models.Export]().WhereEq("id", e.ID).
			WhereEq("status", models.ExportPending).LockForUpdate().First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return nil
			}
			return err
		}
		_, allowed, err := exportAccess(ctx, pending, true)
		if err != nil {
			return err
		}
		if !allowed {
			return failExport(ctx, &pending)
		}
	}
	file, err := storeStream(ctx, e.AccountID, file, src, nil)
	if err != nil {
		return err
	}
	e.Count, e.FileID, e.Size, e.Locked = out.count, &file.ID, file.Size, locked
	e.OmittedCount = out.omittedCount
	e.Status = models.ExportReady
	if locked {
		if err := lockExportedDocuments(ctx, *e, out); err != nil {
			return err
		}
	}
	if e.ID == 0 {
		if err := model.Create(ctx, e); err != nil {
			return err
		}
	} else if err := model.Update(ctx, &pending, db.Values{
		"count": e.Count, "omitted_count": e.OmittedCount, "file_id": e.FileID, "size": e.Size, "locked": e.Locked, "status": e.Status,
	}); err != nil {
		return err
	}
	return announceChange(ctx, e.AccountID)
}

func lockExportedDocuments(ctx context.Context, e models.Export, out exportFile) error {
	table, lock := "invoices", LockInvoice
	if e.Kind == models.ExportExpenses {
		table, lock = "expenses", LockExpense
	}
	type document struct {
		ID        int64
		UpdatedAt time.Time
		LockedAt  *time.Time
	}
	ids := slices.Collect(maps.Keys(out.versions))
	current, err := db.Table(table).Select("id", "updated_at", "locked_at").
		WhereEq("account_id", e.AccountID).WhereIn("id", ids).WhereNull("deleted_at").
		OrderBy("id").LockForUpdate().Get[document](ctx)
	if err != nil {
		return err
	}
	if len(current) != len(ids) {
		return errExportChanged
	}
	for _, doc := range current {
		if !doc.UpdatedAt.Equal(out.versions[doc.ID]) {
			return errExportChanged
		}
	}
	if e.Kind == models.ExportExpenses && e.Format == models.ExportZip {
		files, err := expenseAttachments(ids).Select("id", "expense_id").Get[models.File](ctx)
		if err != nil {
			return err
		}
		if !slices.EqualFunc(files, out.attachments, func(a, b models.File) bool {
			return a.ID == b.ID && *a.ExpenseID == *b.ExpenseID
		}) {
			return errExportChanged
		}
	}
	for _, doc := range current {
		if doc.LockedAt == nil {
			if err := lock(ctx, e.AccountID, doc.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func exportFileName(ctx context.Context, f ExportForm, today date.Date) string {
	if f.InvoiceBundle {
		return lang.Get(ctx, "exports.invoices.bundle")
	}
	prefix := map[models.ExportKind]string{
		models.ExportInvoices: "exports.invoices.file", models.ExportExpenses: "exports.expenses.file", models.ExportRecurring: "exports.recurring.file",
	}[f.Kind]
	return lang.Get(ctx, prefix) + "-" + today.String() + "." + string(f.Format)
}

func SafeFileName(s string) string {
	return unsafeFileName.ReplaceAllString(s, "_")
}

func numberOr(number *string, id int64) string {
	if number != nil && *number != "" {
		return *number
	}
	return strconv.FormatInt(id, 10)
}

func invoicesExport(ctx context.Context, accountID int64, f ExportForm, today date.Date) (exportFile, error) {
	query, err := exportedInvoices(accountID, f, today)
	if err != nil {
		return exportFile{}, err
	}
	rows, err := query.Get(ctx)
	if err != nil {
		return exportFile{}, err
	}
	if len(rows) == 0 {
		return exportFile{}, errExportEmpty
	}
	if f.InvoiceBundle {

		order := make(map[int64]int, len(f.IDs))
		for i, id := range f.IDs {
			if _, seen := order[id]; !seen {
				order[id] = i
			}
		}
		slices.SortFunc(rows, func(a, b models.Invoice) int {
			return cmp.Compare(order[a.ID], order[b.ID])
		})
	}
	out := exportFile{count: len(rows)}
	document, archived := documents.Registry().ArchivedFormat(string(f.Format))
	if archived {
		kept := rows[:0:0]
		for _, r := range rows {
			ok, err := invoiceExportable(ctx, r, document.Key)
			if err != nil {
				return exportFile{}, err
			}
			if ok {
				kept = append(kept, r)
			}
		}
		if len(kept) == 0 {
			return exportFile{}, errNoEInvoice
		}
		out.omittedCount, out.count, rows = len(rows)-len(kept), len(kept), kept
	}
	if f.LockExported {
		out.versions = make(map[int64]time.Time, len(rows))
		for _, r := range rows {
			out.versions[r.ID] = r.UpdatedAt
		}
	}
	switch {
	case f.Format == models.ExportPdf:
		out.write = func(dst io.Writer) error {
			return writeMergedInvoices(ctx, dst, rows)
		}
	case f.Format == models.ExportZip || archived:
		out.write = func(dst io.Writer) error {
			return writeInvoiceArchive(ctx, dst, rows, f.Format)
		}
	case f.Format == models.ExportXml:
		out.data, err = invoicesXML(rows, today)
	default:
		table, terr := invoiceTable(ctx, rows)
		if terr != nil {
			return exportFile{}, terr
		}
		out.data, err = tableFile(ctx, f.Format, lang.Get(ctx, "exports.invoices.sheet"), table)
	}
	return out, err
}

func csvFormat(ctx context.Context) spreadsheet.CSVFormat {
	if languages.Of(ctx).Format().Decimal == "," {
		return spreadsheet.DecimalComma
	}
	return spreadsheet.DecimalPoint
}

func tableFile(ctx context.Context, format models.ExportFormat, sheet string, rows [][]spreadsheet.Cell) ([]byte, error) {
	if format == models.ExportCsv {
		return spreadsheet.CSV(rows, csvFormat(ctx)), nil
	}
	return spreadsheet.XLSX(spreadsheet.Sheet{Name: sheet, Rows: rows})
}

func dateCell(d *date.Date) spreadsheet.Cell {
	if d == nil {
		return spreadsheet.Text("")
	}
	return spreadsheet.Text(d.String())
}

func paymentReferenceColumn(ctx context.Context) string {
	if CurrentCapabilities(ctx).AutomaticPaymentReference {
		return "paymentReferenceAutomatic"
	}
	return "paymentReference"
}

func columnHeader(ctx context.Context, country string, keys ...string) []spreadsheet.Cell {
	cells := make([]spreadsheet.Cell, len(keys))
	for i, key := range keys {
		cells[i] = spreadsheet.Text(languages.ForCountry(ctx, "exports.columns."+key, country))
	}
	return cells
}

func sharedCountry[T any](rows []T, country func(T) string) string {
	if len(rows) == 0 {
		return ""
	}
	shared := country(rows[0])
	for _, r := range rows[1:] {
		if country(r) != shared {
			return ""
		}
	}
	return shared
}

func invoiceTable(ctx context.Context, rows []models.Invoice) ([][]spreadsheet.Cell, error) {
	if err := model.LoadMany(ctx, rows, "tags"); err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	country := sharedCountry(rows, func(r models.Invoice) string { return ValueOr(r.Client.V.Country, "") })
	out := [][]spreadsheet.Cell{columnHeader(ctx, country,
		"number", "type", "customer", "registrationNo", "vatNo", "otherIdentities", "issuedOn", "taxDate", "dueOn", "paidOn",
		paymentReferenceColumn(ctx), "currency", "exchangeRate", "subtotal", "tax", "total", "remaining", "subtotalLocal", "taxLocal", "totalLocal",
		"status", "tags",
	)}
	for _, r := range rows {
		names := make([]string, len(r.Tags))
		for i, tag := range r.Tags {
			names[i] = tag.Name
		}
		client := r.Client.V
		dueOn := r.DueOn
		registration, other := identityCells(ctx, client)
		out = append(out, []spreadsheet.Cell{
			spreadsheet.OptionalText(r.Number), spreadsheet.Text(string(r.DocumentType)), spreadsheet.Text(client.Name), registration,
			spreadsheet.OptionalText(client.VatNo), other, dateCell(&r.IssuedOn), dateCell(r.TaxableFulfillmentDue), dateCell(&dueOn), dateCell(r.PaidOn),
			spreadsheet.OptionalText(r.PaymentReference), spreadsheet.Text(r.Currency), spreadsheet.Number(r.ExchangeRate.String()),
			spreadsheet.Number(r.Subtotal.String()), spreadsheet.Number(r.VatTotal.String()), spreadsheet.Number(r.Total.String()),
			spreadsheet.Number(r.Remaining.String()), spreadsheet.Number(r.SubtotalLocal.String()), spreadsheet.Number(r.VatTotalLocal.String()),
			spreadsheet.Number(r.TotalLocal.String()), spreadsheet.Text(string(r.DisplayStatus(today))),
			spreadsheet.Text(strings.Join(names, ", ")),
		})
	}
	return out, nil
}

type xmlIdentity struct {
	Type string `xml:"type,attr"`
	Code string `xml:",chardata"`
}

type xmlParty struct {
	Name           string        `xml:"name"`
	Street         string        `xml:"street,omitempty"`
	City           string        `xml:"city,omitempty"`
	Zip            string        `xml:"zip,omitempty"`
	Country        string        `xml:"country,omitempty"`
	RegistrationNo string        `xml:"registration_no"`
	VatNo          string        `xml:"vat_no,omitempty"`
	Identities     []xmlIdentity `xml:"identities>identity,omitempty"`
}

func identityCells(ctx context.Context, p models.PartySnapshot) (registration, other spreadsheet.Cell) {
	labelled := make([]string, 0, len(p.Identities))
	for _, id := range otherIdentities(p.Identities) {
		labelled = append(labelled, lang.Get(ctx, "identities."+id.Type)+" "+id.Code)
	}
	return spreadsheet.OptionalText(orNil(RegistrationCode(p.Identities))), spreadsheet.OptionalText(orNil(strings.Join(labelled, ", ")))
}

func xmlPartyOf(p models.PartySnapshot) xmlParty {
	party := xmlParty{
		Name: p.Name, Street: ValueOr(p.Street, ""), City: ValueOr(p.City, ""), Zip: ValueOr(p.Zip, ""), Country: ValueOr(p.Country, ""),
		RegistrationNo: RegistrationCode(p.Identities), VatNo: ValueOr(p.VatNo, ""),
	}
	for _, id := range otherIdentities(p.Identities) {
		party.Identities = append(party.Identities, xmlIdentity{Type: id.Type, Code: id.Code})
	}
	return party
}

type xmlLine struct {
	Name      string `xml:"name"`
	Quantity  string `xml:"quantity"`
	UnitName  string `xml:"unit_name,omitempty"`
	UnitPrice string `xml:"unit_price"`
	VatRate   string `xml:"vat_rate"`
}

type xmlInvoice struct {
	Number                string    `xml:"number"`
	DocumentType          string    `xml:"document_type"`
	PaymentReference      string    `xml:"payment_reference"`
	IssuedOn              string    `xml:"issued_on"`
	TaxableFulfillmentDue string    `xml:"taxable_fulfillment_due"`
	DueOn                 string    `xml:"due_on"`
	PaidOn                string    `xml:"paid_on"`
	Status                string    `xml:"status"`
	Currency              string    `xml:"currency"`
	ExchangeRate          string    `xml:"exchange_rate"`
	PaymentMethod         string    `xml:"payment_method"`
	Client                xmlParty  `xml:"client"`
	Lines                 []xmlLine `xml:"lines>line"`
	Subtotal              string    `xml:"subtotal"`
	VatTotal              string    `xml:"vat_total"`
	Total                 string    `xml:"total"`
	PaidAmount            string    `xml:"paid_amount"`
	SubtotalLocal         string    `xml:"subtotal_local"`
	VatTotalLocal         string    `xml:"vat_total_local"`
	TotalLocal            string    `xml:"total_local"`
}

type xmlExpense struct {
	Number         string    `xml:"number"`
	OriginalNumber string    `xml:"original_number"`
	IssuedOn       string    `xml:"issued_on"`
	DueOn          string    `xml:"due_on"`
	PaidOn         string    `xml:"paid_on"`
	Currency       string    `xml:"currency"`
	ExchangeRate   string    `xml:"exchange_rate"`
	Supplier       xmlParty  `xml:"supplier"`
	Lines          []xmlLine `xml:"lines>line"`
	Subtotal       string    `xml:"subtotal"`
	VatTotal       string    `xml:"vat_total"`
	Total          string    `xml:"total"`
	SubtotalLocal  string    `xml:"subtotal_local"`
	VatTotalLocal  string    `xml:"vat_total_local"`
	TotalLocal     string    `xml:"total_local"`
}

func dateText(d *date.Date) string {
	if d == nil {
		return ""
	}
	return d.String()
}

func xmlLines(lines []models.DocumentLine) []xmlLine {
	out := make([]xmlLine, len(lines))
	for i, l := range lines {
		out[i] = xmlLine{Name: l.Name, Quantity: l.Quantity.String(), UnitName: l.UnitName, UnitPrice: l.UnitPrice.String(), VatRate: l.VatRate.String()}
	}
	return out
}

func xmlDocument(root any) ([]byte, error) {
	data, err := xml.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(append([]byte(xml.Header), data...), '\n'), nil
}

func invoicesXML(rows []models.Invoice, today date.Date) ([]byte, error) {
	doc := struct {
		XMLName  xml.Name     `xml:"invoices"`
		Invoices []xmlInvoice `xml:"invoice"`
	}{}
	for _, r := range rows {
		c := r.Client.V
		dueOn := r.DueOn
		doc.Invoices = append(doc.Invoices, xmlInvoice{
			Number: ValueOr(r.Number, ""), DocumentType: string(r.DocumentType), PaymentReference: ValueOr(r.PaymentReference, ""),
			IssuedOn: r.IssuedOn.String(), TaxableFulfillmentDue: dateText(r.TaxableFulfillmentDue), DueOn: dateText(&dueOn),
			PaidOn: dateText(r.PaidOn), Status: string(r.DisplayStatus(today)), Currency: r.Currency,
			ExchangeRate: r.ExchangeRate.String(), PaymentMethod: string(r.PaymentMethod),
			Client: xmlPartyOf(c),
			Lines:  xmlLines(r.Lines.V), Subtotal: r.Subtotal.String(), VatTotal: r.VatTotal.String(), Total: r.Total.String(),
			PaidAmount: r.PaidAmount.String(), SubtotalLocal: r.SubtotalLocal.String(), VatTotalLocal: r.VatTotalLocal.String(),
			TotalLocal: r.TotalLocal.String(),
		})
	}
	return xmlDocument(doc)
}

func expensesExport(ctx context.Context, accountID int64, f ExportForm, today date.Date) (exportFile, error) {
	query, err := exportedExpenses(accountID, f, today)
	if err != nil {
		return exportFile{}, err
	}
	var rows []models.Expense
	if f.Format == models.ExportZip {
		rows, err = query.Select("id", "number", "updated_at").Get[models.Expense](ctx)
	} else {
		rows, err = query.Get(ctx)
	}
	if err != nil {
		return exportFile{}, err
	}
	if len(rows) == 0 {
		return exportFile{}, errExportEmpty
	}
	out := exportFile{count: len(rows)}
	switch f.Format {
	case models.ExportZip:
		ids := make([]int64, len(rows))
		for i, row := range rows {
			ids[i] = row.ID
		}
		out.attachments, err = expenseAttachments(ids).Get(ctx)
		if err != nil {
			return exportFile{}, err
		}
		included := make(map[int64]bool, len(rows))
		for _, file := range out.attachments {
			included[*file.ExpenseID] = true
		}
		if len(included) == 0 {
			return exportFile{}, errExportEmpty
		}
		out.omittedCount = len(rows) - len(included)
		out.count = len(included)
		rows = slices.DeleteFunc(rows, func(e models.Expense) bool { return !included[e.ID] })
		out.write = func(dst io.Writer) error {
			return writeExpenseAttachments(ctx, dst, rows, out.attachments)
		}
	case models.ExportIsdocZip:
		out.write = func(dst io.Writer) error {
			return writeExpenseISDOC(ctx, dst, rows)
		}
	case models.ExportXml:
		out.data, err = expensesXML(rows)
	default:
		out.data, err = tableFile(ctx, f.Format, lang.Get(ctx, "exports.expenses.sheet"), expenseTable(ctx, rows))
	}
	if f.LockExported {
		out.versions = make(map[int64]time.Time, len(rows))
		for _, r := range rows {
			out.versions[r.ID] = r.UpdatedAt
		}
	}
	return out, err
}

func supplierOf(e models.Expense) models.PartySnapshot {
	if e.Supplier == nil {
		return models.PartySnapshot{}
	}
	return e.Supplier.V
}

func expenseTable(ctx context.Context, rows []models.Expense) [][]spreadsheet.Cell {
	country := sharedCountry(rows, func(r models.Expense) string {
		if r.Supplier == nil {
			return ""
		}
		return ValueOr(r.Supplier.V.Country, "")
	})
	out := [][]spreadsheet.Cell{columnHeader(ctx, country,
		"number", "originalNumber", "supplier", "registrationNo", "description", "issuedOn", "taxDate", "dueOn", "paidOn",
		paymentReferenceColumn(ctx), "currency", "exchangeRate", "subtotal", "tax", "total", "subtotalLocal", "taxLocal", "totalLocal",
		"otherIdentities",
	)}
	for _, r := range rows {
		supplier := supplierOf(r)
		registration, other := identityCells(ctx, supplier)
		out = append(out, []spreadsheet.Cell{
			spreadsheet.OptionalText(r.Number), spreadsheet.OptionalText(r.OriginalNumber), spreadsheet.Text(supplier.Name), registration, spreadsheet.OptionalText(r.Description),
			dateCell(&r.IssuedOn), dateCell(r.TaxableFulfillmentDue), dateCell(r.DueOn), dateCell(r.PaidOn), spreadsheet.OptionalText(r.PaymentReference),
			spreadsheet.Text(r.Currency), spreadsheet.Number(r.ExchangeRate.String()), spreadsheet.Number(r.Subtotal.String()),
			spreadsheet.Number(r.VatTotal.String()), spreadsheet.Number(r.Total.String()), spreadsheet.Number(r.SubtotalLocal.String()),
			spreadsheet.Number(r.VatTotalLocal.String()), spreadsheet.Number(r.TotalLocal.String()), other,
		})
	}
	return out
}

func expensesXML(rows []models.Expense) ([]byte, error) {
	doc := struct {
		XMLName  xml.Name     `xml:"expenses"`
		Expenses []xmlExpense `xml:"expense"`
	}{}
	for _, r := range rows {
		supplier := supplierOf(r)
		doc.Expenses = append(doc.Expenses, xmlExpense{
			Number: ValueOr(r.Number, ""), OriginalNumber: ValueOr(r.OriginalNumber, ""), IssuedOn: r.IssuedOn.String(), DueOn: dateText(r.DueOn),
			PaidOn: dateText(r.PaidOn), Currency: r.Currency, ExchangeRate: r.ExchangeRate.String(), Supplier: xmlPartyOf(supplier),
			Lines: xmlLines(r.Lines.V), Subtotal: r.Subtotal.String(), VatTotal: r.VatTotal.String(), Total: r.Total.String(),
			SubtotalLocal: r.SubtotalLocal.String(), VatTotalLocal: r.VatTotalLocal.String(), TotalLocal: r.TotalLocal.String(),
		})
	}
	return xmlDocument(doc)
}

func recurringExport(ctx context.Context, accountID int64, format models.ExportFormat) (exportFile, error) {
	rows, err := model.Query[models.Generator]().WhereEq("account_id", accountID).WhereEq("recurring", true).
		OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return exportFile{}, err
	}
	table := [][]spreadsheet.Cell{columnHeader(ctx, "", "name", "active", "start", "interval", "nextIssue", "end", "sendEmail", "currency", "total")}
	for _, g := range rows {
		unit := recurrenceUnitLabel(ctx, g.PeriodUnit, g.PeriodCount)
		table = append(table, []spreadsheet.Cell{
			spreadsheet.Text(g.Name), spreadsheet.Text(yesNo(ctx, g.Active)), dateCell(g.StartOn),
			spreadsheet.Text(strconv.Itoa(g.PeriodCount) + " " + unit), dateCell(g.NextOccurrenceOn), dateCell(g.EndOn),
			spreadsheet.Text(yesNo(ctx, g.SendEmail)), spreadsheet.Text(g.Currency), spreadsheet.Number(g.Total.String()),
		})
	}
	data, err := tableFile(ctx, format, lang.Get(ctx, "exports.recurring.sheet"), table)
	return exportFile{data: data, count: len(rows)}, err
}

func yesNo(ctx context.Context, v bool) string {
	if v {
		return lang.Get(ctx, "exports.yes")
	}
	return lang.Get(ctx, "exports.no")
}

func ExportsOf(ctx context.Context, accountID int64, bundles bool) ([]models.ExportView, error) {
	return db.Table("exports").LeftJoin("users", "users.id", "=", "exports.created_by_id").
		Select("exports.*").SelectRaw("users.name as author").
		WhereEq("exports.account_id", accountID).
		WhereRaw("coalesce(exports.filters->>'invoice_bundle', 'false') = ?", strconv.FormatBool(bundles)).
		WhereGe("exports.created_at", date.Now(ctx).Add(-exportsKeptFor)).
		OrderByDesc("exports.created_at").OrderByDesc("exports.id").Get[models.ExportView](ctx)
}

func PurgeExports(ctx context.Context) (int, error) {
	const pendingLifetime = 24 * time.Hour
	now := date.Now(ctx)
	stale := model.Query[models.Export]().WhereEq("status", models.ExportPending).
		WhereLe("created_at", now.Add(-pendingLifetime)).Select("id")
	for id, err := range stale.LazyByID[int64](ctx, sweepPageSize, "id") {
		if err != nil {
			return 0, err
		}
		if err := FailPendingExport(ctx, id); err != nil {
			return 0, err
		}
	}
	cutoff := now.Add(-exportsKeptFor)
	expiredExports := db.Table("exports").Select("file_id").WhereLt("created_at", cutoff)
	files := model.Query[models.File]().WhereIn("id", expiredExports)
	removed := 0
	for batch, err := range files.ChunkByID(ctx, sweepPageSize) {
		if err != nil {
			return removed, err
		}
		if err := deleteFiles(ctx, batch); err != nil {
			return removed, err
		}
		removed += len(batch)
	}
	_, err := model.Query[models.Export]().WhereNull("file_id").WhereLt("created_at", cutoff).Delete(ctx)
	return removed, err
}
