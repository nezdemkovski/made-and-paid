package actions

import (
	"context"
	"errors"
	"fmt"
	"go.laravel.com/config"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/invopop/gobl/currency"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	laravelevent "go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/services"
	"app/support/apierr"
	"app/support/eet"
	"app/support/money"
	"app/support/numbering"
	"app/support/tax/countries/cz"
	taxeet "app/support/tax/countries/cz/eet"
	"app/support/tax/reports"
)

const (
	FiscalizationEET         = cz.FiscalizationEET
	eetAbandonedMonths       = 1
	EetLatestSales           = 5
	eetCertificateMaxBytes   = 64 << 10
	eetCertificateKilobytes  = 64
	eetCashRegisterMaxLength = 20
	eetVerificationNumber    = "1"
	eetVerificationTotal     = 1
	eetSwitchedOff           = "EET is switched off"
)

var (
	errEetCertificateRequired = apierr.BadRequest("EET_CERTIFICATE_REQUIRED", "Upload the certificate and its password").On("certificate_file")
	errEetCertificateInvalid  = apierr.BadRequest("EET_CERTIFICATE_INVALID", "The certificate cannot be opened with this password").On("certificate_file")
	errEetVerificationRefused = apierr.BadRequest("EET_VERIFICATION_REFUSED", "EET refused the verification message")
	errEetUnavailable         = apierr.BadRequest("EET_UNAVAILABLE", "EET did not answer the verification message; try again later")
	errEetNumberFormat        = apierr.BadRequest("EET_NUMBER_FORMAT", "Invoice numbers must have at most 25 letters without diacritics, digits, spaces or . , : ; / # - _ for EET")
	errEetRecorded            = apierr.BadRequest("EET_SALE_RECORDED", "The invoice is recorded in EET: its amount, number, currency and VAT can't change and it can't be deleted")
)

type EetSettingsForm struct {
	CertificateFile     *web.Upload `json:"certificate_file,omitempty"`
	CertificatePassword *string     `json:"certificate_password,omitempty"`
	Eic                 string      `json:"eic" transform:"uppercase"`
	UnitNumber          string      `json:"unit_number"`
	CashRegister        string      `json:"cash_register"`
	InvoiceDefault      bool        `json:"invoice_default"`
	Playground          bool        `json:"playground"`
}

func (f *EetSettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CertificateFile, rule.File, rule.Extensions("p12", "pfx"), rule.Max(eetCertificateKilobytes)),
		rule.Field(&f.CertificatePassword, rule.Max(255)),
		rule.Field(&f.Eic, rule.Required, rule.Regex(`^CZ[0-9]{8,10}$`)),
		rule.Field(&f.UnitNumber, rule.Required, rule.Regex(`^[1-9][0-9]{0,8}$`)),
		rule.Field(&f.CashRegister, rule.Required, rule.Max(eetCashRegisterMaxLength), rule.Regex(`^[0-9a-zA-Z\.,:;/#\-_ ]+$`)),
	)
}

type EetSettingsView struct {
	Configured           bool    `json:"configured"`
	Eic                  string  `json:"eic"`
	UnitNumber           string  `json:"unit_number"`
	CashRegister         string  `json:"cash_register"`
	InvoiceDefault       bool    `json:"invoice_default"`
	Playground           bool    `json:"playground"`
	PlaygroundAvailable  bool    `json:"playground_available"`
	CertificateSubject   *string `json:"certificate_subject"`
	CertificateExpiresAt *string `json:"certificate_expires_at"`
	RenewalError         *string `json:"renewal_error"`
}

type EetSaved struct {
	EicDiffers     bool
	CertificateEic string
}

func invoiceFiscalizationDefault(ctx context.Context, accountID int64) (*bool, error) {
	enabled, err := model.Query[models.EetSettings]().WhereEq("account_id", accountID).Value[*bool](ctx, "invoice_default")
	if db.IsNotFound(err) {
		return nil, nil
	}
	return enabled, err
}

func HasEetSettings(ctx context.Context, accountID int64) (bool, error) {
	if CurrentCapabilities(ctx).Fiscalization != FiscalizationEET {
		return false, nil
	}
	return model.Query[models.EetSettings]().WhereEq("account_id", accountID).Exists(ctx)
}

func EetSettingsOf(ctx context.Context, accountID int64) (*models.EetSettings, error) {
	s, err := model.Query[models.EetSettings]().WhereEq("account_id", accountID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func EetSettingsViewOf(ctx context.Context, accountID int64) (EetSettingsView, error) {
	s, err := EetSettingsOf(ctx, accountID)
	if err != nil {
		return EetSettingsView{}, err
	}
	if s == nil {
		company, err := CompanyOf(ctx, accountID)
		if err != nil {
			return EetSettingsView{}, err
		}
		available := eetPlaygroundAvailable(ctx)
		return EetSettingsView{Eic: strings.ToUpper(ValueOr(company.VatNo, "")), Playground: available, PlaygroundAvailable: available}, nil
	}
	expires := s.CertificateExpiresAt.Format(time.DateOnly)
	return EetSettingsView{
		Configured: true, Eic: s.Eic, UnitNumber: s.UnitNumber, CashRegister: s.CashRegister, InvoiceDefault: s.InvoiceDefault,
		Playground: s.Playground, PlaygroundAvailable: eetPlaygroundAvailable(ctx), CertificateSubject: &s.CertificateSubject, CertificateExpiresAt: &expires, RenewalError: s.RenewalError,
	}, nil
}

func LatestEetSalesOf(ctx context.Context, accountID int64) ([]models.EetSaleView, error) {
	return eetSaleQuery(accountID).Limit(EetLatestSales).Get[models.EetSaleView](ctx)
}

func EetSalePageOf(ctx context.Context, accountID int64, page pagination.Page) (*pagination.Paginator[models.EetSaleView], error) {
	return eetSaleQuery(accountID).Paginate[models.EetSaleView](ctx, page)
}

func eetSaleQuery(accountID int64) *db.Query {
	return db.Table("eet_sales").Join("invoices", "invoices.id", "=", "eet_sales.invoice_id").
		Select("eet_sales.id", "eet_sales.invoice_id", "eet_sales.kind", "eet_sales.status", "eet_sales.environment",
			"eet_sales.number", "eet_sales.total", "eet_sales.sold_at", "eet_sales.pok", "eet_sales.error").
		SelectRaw("invoices.client->>'name' as client_name").
		WhereEq("eet_sales.account_id", accountID).
		OrderByDesc("eet_sales.sold_at").OrderByDesc("eet_sales.id")
}

func SaveEetSettings(ctx context.Context, accountID int64, f EetSettingsForm) (EetSaved, error) {
	f.Playground = f.Playground && eetPlaygroundAvailable(ctx)
	existing, err := EetSettingsOf(ctx, accountID)
	if err != nil {
		return EetSaved{}, err
	}
	creds, err := eetCredentials(f, existing)
	if err != nil {
		return EetSaved{}, err
	}
	if err := assertNumbersFitEet(ctx, accountID); err != nil {
		return EetSaved{}, err
	}
	client := services.From(ctx).Eet
	cert, err := client.Inspect(creds)
	if err != nil {
		return EetSaved{}, errEetCertificateInvalid
	}
	if err := verifyEet(ctx, accountID, creds, f); err != nil {
		return EetSaved{}, err
	}
	values := db.Values{
		"certificate_subject": cert.Subject, "certificate_expires_at": cert.ExpiresAt, "eic": f.Eic,
		"unit_number": f.UnitNumber, "cash_register": f.CashRegister, "invoice_default": f.InvoiceDefault,
		"playground": f.Playground,
	}
	if f.CertificateFile != nil {
		values["certificate"], values["certificate_password"] = creds.Certificate, creds.Password
		for _, c := range []string{"renewal_request_id", "renewal_ack_id", "renewal_poll_at", "renewal_error", "renewal_failed_at", "renewal_warned_at"} {
			values[c] = nil
		}
	}
	if existing == nil {
		s := models.EetSettings{
			AccountID: accountID, CertificateSubject: cert.Subject, CertificateExpiresAt: cert.ExpiresAt, Eic: f.Eic,
			UnitNumber: f.UnitNumber, CashRegister: f.CashRegister, InvoiceDefault: f.InvoiceDefault, Playground: f.Playground,
		}
		s.Certificate.Value = creds.Certificate
		s.CertificatePassword = &crypt.Encrypted[string]{Value: creds.Password}
		err = model.Create(ctx, &s)
	} else {
		err = model.Update(ctx, existing, values)
	}
	if err != nil {
		return EetSaved{}, err
	}
	if err := queueWaitingEetSales(ctx, accountID); err != nil {
		return EetSaved{}, err
	}
	return EetSaved{EicDiffers: cert.TaxID != "" && cert.TaxID != f.Eic, CertificateEic: cert.TaxID}, nil
}

func PurgeAbandonedEetSales(ctx context.Context) (int, error) {
	cutoff := date.Now(ctx).AddDate(0, eetAbandonedMonths*-1, 0)
	dropped, err := model.Query[models.EetSale]().WhereIn("status", []models.EetSaleStatus{models.EetPending, models.EetWaitingCertificate}).
		WhereLt("updated_at", cutoff).
		WhereNotExists(db.Table("eet_settings").WhereColumn("account_id", "=", "eet_sales.account_id")).
		Delete(ctx)
	return int(dropped), err
}

func DisableEet(ctx context.Context, accountID int64) error {
	_, err := model.Query[models.EetSettings]().WhereEq("account_id", accountID).Delete(ctx)
	return err
}

func eetCredentials(f EetSettingsForm, existing *models.EetSettings) (eet.Credentials, error) {
	if f.CertificateFile == nil {
		if existing == nil {
			return eet.Credentials{}, errEetCertificateRequired
		}
		password := ""
		if existing.CertificatePassword != nil {
			password = existing.CertificatePassword.Value
		}
		return eet.Credentials{Certificate: existing.Certificate.Value, Password: password}, nil
	}
	file, err := f.CertificateFile.Open()
	if err != nil {
		return eet.Credentials{}, fmt.Errorf("open eet certificate: %w", err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, eetCertificateMaxBytes))
	if err != nil {
		return eet.Credentials{}, fmt.Errorf("read eet certificate: %w", err)
	}
	return eet.Credentials{Certificate: data, Password: ValueOr(f.CertificatePassword, "")}, nil
}

func assertNumbersFitEet(ctx context.Context, accountID int64) error {
	formats, err := model.Query[models.NumberSeries]().WhereEq("account_id", accountID).
		WhereIn("type", []models.NumberSeriesType{models.SeriesInvoice, models.SeriesTaxDocument}).Pluck[string](ctx, "format")
	if err != nil {
		return err
	}
	today := models.Today(ctx)
	for _, format := range formats {
		most, err := numbering.MaxSequence(format)
		if err != nil {
			return err
		}
		longest, err := numbering.Render(format, today, most)
		if err != nil {
			return err
		}
		if !taxeet.NumberFits(longest) {
			return errEetNumberFormat.With("format", format)
		}
	}
	return nil
}

func verifyEet(ctx context.Context, accountID int64, creds eet.Credentials, f EetSettingsForm) error {
	supplier, err := SupplierOf(ctx, accountID)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	env, err := taxeet.Payment(taxeet.Sale{
		TaxID: f.Eic, SupplierName: supplier.Name, Unit: f.UnitNumber, Device: f.CashRegister, Number: eetVerificationNumber,
		SoldAt: now, Total: money.MustAmount(numeric.FromInt(eetVerificationTotal)),
	})
	if err != nil {
		return errEetVerificationRefused.With("reason", err.Error())
	}
	_, err = services.From(ctx).Eet.Send(ctx, eet.Message{Credentials: creds, Production: !f.Playground, Envelope: env, Verify: true, At: now, SoldAt: now})
	switch {
	case err == nil:
		return nil
	case errors.Is(err, eet.ErrCertificate):
		return errEetCertificateInvalid
	case errors.Is(err, eet.ErrUnavailable):
		return errEetUnavailable.With("reason", err.Error())
	}
	return errEetVerificationRefused.With("reason", err.Error())
}

func InvoiceEetOf(ctx context.Context, invoiceID int64) (*models.InvoiceEet, error) {
	sales, err := invoiceEetSales(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	sale, ok := sales[invoiceID]
	if !ok {
		return nil, nil
	}
	return &sale, nil
}

func invoiceEetSales(ctx context.Context, ids ...int64) (map[int64]models.InvoiceEet, error) {
	sales := map[int64]models.InvoiceEet{}
	if len(ids) == 0 {
		return sales, nil
	}
	list, err := model.Query[models.EetSale]().WhereIn("invoice_id", ids).WhereEq("kind", models.EetSaleKindSale).Get(ctx)
	for _, s := range list {
		sales[s.InvoiceID] = models.InvoiceEet{Status: s.Status, Pok: s.Pok, Error: s.Error}
	}
	return sales, err
}

func eetRecorded(ctx context.Context, invoiceID int64) (bool, error) {
	return model.Query[models.EetSale]().WhereEq("invoice_id", invoiceID).WhereEq("kind", models.EetSaleKindSale).
		WhereNe("status", models.EetRejected).Exists(ctx)
}

func assertNotInEet(ctx context.Context, invoiceID int64) error {
	recorded, err := eetRecorded(ctx, invoiceID)
	return errIf(err, recorded, errEetRecorded)
}

func assertEetKeeps(ctx context.Context, existing models.Invoice, b BuiltInvoice) error {
	recorded, err := eetRecorded(ctx, existing.ID)
	if err != nil || !recorded {
		return err
	}
	number, _ := b.values["number"].(*string)
	switch {
	case b.Draft, b.DocumentType != existing.DocumentType, ValueOr(number, "") != ValueOr(existing.Number, ""),
		b.values["currency"] != existing.Currency, b.Total.Cmp(existing.Total) != 0, b.Payable.Cmp(existing.Payable) != 0, b.TotalLocal.Cmp(existing.TotalLocal) != 0,
		b.VatTotal.Cmp(existing.VatTotal) != 0, b.Subtotal.Cmp(existing.Subtotal) != 0:
		return errEetRecorded
	}
	return nil
}

func recordsInEet(i models.Invoice) bool {
	return i.Fiscalization && !i.Draft && i.DeletedAt == nil && i.DocumentType != models.DocumentTypeProforma &&
		i.Status != models.InvoiceCancelled && i.Number != nil && i.Payable.Sign() != 0
}

func recordEetSale(ctx context.Context, accountID, invoiceID int64, transactionAt string) error {
	if CurrentCapabilities(ctx).Fiscalization != FiscalizationEET {
		return nil
	}
	s, err := EetSettingsOf(ctx, accountID)
	if err != nil || s == nil {
		return err
	}
	i, err := Find[models.Invoice](ctx, accountID, invoiceID)
	if err != nil || !recordsInEet(i) {
		return err
	}
	total := i.TotalLocal
	if i.AdvancesTotal.Sign() != 0 {
		total = money.FromAmount(reports.LocalAmount(reports.Conversion{Amount: money.MustAmount(i.Payable), Rate: money.MustAmount(i.ExchangeRate), Currency: currency.CZK}).Amount)
	}
	if total.Sign() == 0 {
		return nil
	}
	status, failure := models.EetPending, (*string)(nil)
	if !taxeet.NumberFits(*i.Number) {
		status, failure = models.EetRejected, new(fmt.Sprintf("The number %s does not fit EET: at most 25 letters without diacritics, digits, spaces or . , : ; / # - _", *i.Number))
	}
	now := date.Now(ctx)
	soldAt := now
	if transactionAt != "" {
		at, parseErr := time.Parse(time.RFC3339, transactionAt)
		if parseErr != nil || at.After(now) || at.IsZero() {
			return apierr.BadRequest("EET_TRANSACTION_TIME_INVALID", "Enter the actual payment, instruction or refund time with a UTC offset, no later than now.").On("eet_transaction_at")
		}
		if recorded, err := eetRecorded(ctx, invoiceID); err != nil || recorded {
			return errIf(err, recorded, errEetRecorded)
		}
		soldAt = at
	}
	ids, err := db.Select[int64](ctx, `insert into eet_sales (account_id, invoice_id, kind, status, environment, number, total, sold_at,
		eic, unit_number, cash_register, error, created_at, updated_at)
		select account_id, id, ?, ?, ?, number, ?, ?, ?, ?, ?, ?, ?, ? from invoices where id = ?
		on conflict (invoice_id, kind) do update set status = excluded.status, environment = excluded.environment,
		number = excluded.number, total = excluded.total, sold_at = excluded.sold_at, eic = excluded.eic,
		unit_number = excluded.unit_number, cash_register = excluded.cash_register, error = excluded.error, attempts = 0,
		pok = null, warnings = '[]', transaction_id = null, last_attempt_at = null,
		updated_at = excluded.updated_at
		where eet_sales.status = ? returning id`,
		models.EetSaleKindSale, status, s.Environment(), total, soldAt, s.Eic, s.UnitNumber, s.CashRegister, failure, now, now, invoiceID,
		models.EetRejected)
	if err != nil || len(ids) == 0 {
		return err
	}
	if status == models.EetRejected {
		return eetRejected(ctx, i, ids[0], *failure)
	}
	return laravelevent.Dispatch(ctx, events.EetSaleQueued{SaleID: ids[0]})
}

func recordEetStorno(ctx context.Context, i models.Invoice, refundedAt string) error {
	original, err := model.Query[models.EetSale]().WhereEq("invoice_id", i.ID).WhereEq("kind", models.EetSaleKindSale).LockForUpdate().First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	now := date.Now(ctx)
	soldAt := now
	missing := db.IsNotFound(err) || original.Status == models.EetRejected
	if refundedAt != "" {
		at, parseErr := time.Parse(time.RFC3339, refundedAt)
		if parseErr != nil || missing || at.Before(original.SoldAt.Truncate(time.Second)) || at.After(now) {
			return apierr.BadRequest("EET_REFUND_TIME_INVALID", "Enter a refund time with a UTC offset between the recorded sale and now.")
		}
		soldAt = at
	}
	if missing {
		return nil
	}
	ids, err := db.Select[int64](ctx, `insert into eet_sales (account_id, invoice_id, kind, status, environment, number, total, sold_at,
		eic, unit_number, cash_register, created_at, updated_at)
		select account_id, invoice_id, ?, ?, environment, number, ?, ?, eic, unit_number, cash_register, ?, ?
		from eet_sales where id = ? on conflict (invoice_id, kind) do nothing returning id`,
		models.EetSaleKindStorno, models.EetPending, money.FromAmount(money.MustAmount(original.Total).Negate()), soldAt, now, now, original.ID)
	if err != nil || len(ids) == 0 {
		return err
	}
	return laravelevent.Dispatch(ctx, events.EetSaleQueued{SaleID: ids[0]})
}

func readyEetSales() *db.Query {
	return db.Table("eet_sales").WhereIn("status", models.EetUnsentStatuses).
		WhereRaw(`exists (select 1 from eet_settings e where e.account_id = eet_sales.account_id
			and eet_sales.environment = case when e.playground then ? else ? end)`, models.EetPlayground, models.EetProduction).
		OrderBy("id")
}

func queueWaitingEetSales(ctx context.Context, accountID int64) error {
	ids, err := readyEetSales().WhereEq("account_id", accountID).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := laravelevent.Dispatch(ctx, events.EetSaleQueued{SaleID: id}); err != nil {
			return err
		}
	}
	return nil
}

type dueEetSale struct {
	ID        int64 `db:"id"`
	AccountID int64 `db:"account_id"`
}

func SendDueEetSales(ctx context.Context) (int, error) {
	due, err := readyEetSales().Select("id", "account_id").Get[dueEetSale](ctx)
	if err != nil {
		return 0, err
	}
	return eachAccount(ctx, due, func(s dueEetSale) (int64, string) { return s.AccountID, fmt.Sprintf("eet sale %d", s.ID) },
		func(ctx context.Context, s dueEetSale) (int, error) {
			if CurrentCapabilities(ctx).Fiscalization != FiscalizationEET {
				return 0, nil
			}
			return 1, SendEetSale(ctx, s.ID)
		})
}

func SendEetSale(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		sale, err := model.Query[models.EetSale]().WhereEq("id", id).WhereIn("status", models.EetUnsentStatuses).
			LockForUpdate().SkipLocked().First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		ctx, err = WithAccountLocation(ctx, sale.AccountID)
		if err != nil || CurrentCapabilities(ctx).Fiscalization != FiscalizationEET {
			return err
		}
		if sale.Kind == models.EetSaleKindStorno {
			ready, err := model.Query[models.EetSale]().WhereEq("invoice_id", sale.InvoiceID).WhereEq("kind", models.EetSaleKindSale).
				WhereIn("status", models.EetConfirmedStatuses).Exists(ctx)
			if err != nil || !ready {
				return err
			}
		}
		s, err := EetSettingsOf(ctx, sale.AccountID)
		if err != nil {
			return err
		}
		if s == nil {
			_, err := model.Query[models.EetSale]().WhereEq("id", id).Update(ctx, db.Values{"error": eetSwitchedOff})
			return err
		}
		if s.Environment() != sale.Environment {
			return nil
		}
		return sendEetSale(ctx, sale, *s)
	})
}

func sendEetSale(ctx context.Context, sale models.EetSale, s models.EetSettings) error {
	if err := announceChange(ctx, sale.AccountID); err != nil {
		return err
	}
	i, err := Find[models.Invoice](ctx, sale.AccountID, sale.InvoiceID)
	if err != nil {
		return err
	}
	supplier, err := SupplierOf(ctx, sale.AccountID)
	if err != nil {
		return err
	}
	total, err := money.ToAmount(sale.Total)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	resend := false
	if sale.Attempts > 0 {
		resend, err = db.Table("eet_sale_attempts").WhereEq("eet_sale_id", sale.ID).WhereEq("environment", sale.Environment).WhereEq("sold_at", sale.SoldAt).WhereNotNull("request").Exists(ctx)
		if err != nil {
			return err
		}
	}
	values := db.Values{"attempts": sale.Attempts + 1, "last_attempt_at": now, "updated_at": now}
	env, err := taxeet.Payment(taxeet.Sale{
		TaxID: sale.Eic, SupplierName: supplier.Name, Unit: sale.UnitNumber, Device: sale.CashRegister, Number: sale.Number,
		SoldAt: sale.SoldAt, Total: total,
	})
	var reply eet.Reply
	if err == nil {
		password := ""
		if s.CertificatePassword != nil {
			password = s.CertificatePassword.Value
		}
		reply, err = services.From(ctx).Eet.Send(ctx, eet.Message{
			Credentials: eet.Credentials{Certificate: s.Certificate.Value, Password: password},
			Production:  sale.Environment == models.EetProduction, Envelope: env, Resend: resend, At: now, SoldAt: sale.SoldAt,
		})
	} else {
		err = fmt.Errorf("%w: %w", eet.ErrRefused, err)
	}
	status := eetAttemptStatus(reply, err)
	values["status"], values["transaction_id"] = status, nonEmpty(reply.TransactionID)
	attempt := db.Values{
		"account_id": sale.AccountID, "invoice_id": sale.InvoiceID, "eet_sale_id": sale.ID,
		"kind": sale.Kind, "environment": sale.Environment, "attempted_at": now, "resend": resend,
		"number": sale.Number, "total": sale.Total, "sold_at": sale.SoldAt,
		"status": status, "transaction_id": values["transaction_id"], "error_code": nonEmpty(eet.ErrorCode(err)),
	}
	if reply.Request != nil {
		attempt["request"] = db.NewJSON(reply.Request)
	}
	if reply.Header != nil || reply.Rejection != nil || reply.POK != "" || len(reply.Warnings) > 0 {
		attempt["reply"] = db.NewJSON(reply)
	}
	if err != nil {
		attempt["error"], values["error"] = err.Error(), err.Error()
	}
	if saveErr := db.Table("eet_sale_attempts").Insert(ctx, attempt); saveErr != nil {
		return saveErr
	}
	if err == nil {
		return eetConfirmed(ctx, i, sale, reply, values)
	}
	if _, err := model.Query[models.EetSale]().WhereEq("id", sale.ID).Update(ctx, values); err != nil {
		return err
	}
	if status != models.EetRejected {
		return nil
	}
	if sale.Kind == models.EetSaleKindSale {
		_, deleteErr := model.Query[models.EetSale]().WhereEq("invoice_id", sale.InvoiceID).
			WhereEq("kind", models.EetSaleKindStorno).WhereEq("status", models.EetPending).WhereEq("attempts", 0).Delete(ctx)
		if deleteErr != nil {
			return deleteErr
		}
	}
	return eetRejected(ctx, i, sale.ID, err.Error())
}

func eetAttemptStatus(reply eet.Reply, err error) models.EetSaleStatus {
	switch {
	case errors.Is(err, eet.ErrCertificate):
		return models.EetWaitingCertificate
	case errors.Is(err, eet.ErrUnavailable):
		return models.EetPending
	case err != nil:
		return models.EetRejected
	case len(reply.Warnings) > 0:
		return models.EetRecordedWithWarning
	default:
		return models.EetRecorded
	}
}

func eetConfirmed(ctx context.Context, i models.Invoice, sale models.EetSale, reply eet.Reply, values db.Values) error {
	warnings := make([]models.EetWarning, 0, len(reply.Warnings))
	for _, w := range reply.Warnings {
		warnings = append(warnings, models.EetWarning{Code: w.Code, Message: w.Message})
	}
	values["pok"], values["warnings"], values["error"], values["recorded_at"] = reply.POK, db.NewJSON(warnings), nil, values["last_attempt_at"]
	if _, err := model.Query[models.EetSale]().WhereEq("id", sale.ID).Update(ctx, values); err != nil {
		return err
	}
	if sale.Kind == models.EetSaleKindStorno {
		_, err := model.Query[models.EetSale]().WhereEq("invoice_id", sale.InvoiceID).WhereEq("kind", models.EetSaleKindSale).
			Update(ctx, db.Values{"status": models.EetCancelled, "updated_at": values["updated_at"]})
		if err != nil {
			return err
		}
		return invoiceEvent(ctx, i, models.EventEetSaleCancelled, &reply.POK)
	}
	if err := invoiceEvent(ctx, i, models.EventEetSaleRecorded, &reply.POK); err != nil {
		return err
	}
	storno, err := model.Query[models.EetSale]().WhereEq("invoice_id", sale.InvoiceID).WhereEq("kind", models.EetSaleKindStorno).
		WhereIn("status", models.EetUnsentStatuses).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range storno {
		if err := laravelevent.Dispatch(ctx, events.EetSaleQueued{SaleID: id}); err != nil {
			return err
		}
	}
	return nil
}

func eetRejected(ctx context.Context, i models.Invoice, saleID int64, reason string) error {
	if err := invoiceEvent(ctx, i, models.EventEetSaleRejected, &reason); err != nil {
		return err
	}
	attempt, err := model.Query[models.EetSale]().WhereEq("id", saleID).Value[int](ctx, "attempts")
	if err != nil {
		return err
	}
	key := "eet-sale:" + strconv.FormatInt(saleID, 10) + ":" + strconv.Itoa(attempt) + ":" + strconv.FormatInt(date.Now(ctx).Unix(), 10)
	return raiseTodo(ctx, i.AccountID, models.TodoEetSaleRejected, key, todoRefs{invoiceID: &i.ID})
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func eetPlaygroundAvailable(ctx context.Context) bool {
	return config.From(ctx).App.Env != config.Production
}
