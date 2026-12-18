package actions

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/models"
	"app/support/apierr"
	"app/support/numbering"
)

var (
	ErrNumberSeriesNotFound = apierr.NotFound("NUMBER_SERIES_NOT_FOUND", "Number series not found")
	errSeriesType           = apierr.BadRequest("NUMBER_SERIES_TYPE", "The number series belongs to another document type").On("number_series_id")
	errSeriesFull           = apierr.BadRequest("NUMBER_SERIES_FULL", "The number series is exhausted").On("number_series_id")
	errNumberTaken          = apierr.Conflict("NUMBER_TAKEN", "The number is already used by another document").On("number")
)

type Allocation struct {
	Number   string
	SeriesID int64
	Period   string
	Sequence int
}

var numberedTables = map[models.NumberSeriesType]struct {
	table string
	types []models.DocumentType
}{
	models.SeriesInvoice:     {"invoices", []models.DocumentType{models.DocumentTypeInvoice, models.DocumentTypeCorrection}},
	models.SeriesProforma:    {"invoices", []models.DocumentType{models.DocumentTypeProforma}},
	models.SeriesTaxDocument: {"invoices", []models.DocumentType{models.DocumentTypeTaxDocument}},
	models.SeriesEstimate:    {"estimates", nil},
	models.SeriesExpense:     {"expenses", nil},
}

func lockNumbering(ctx context.Context, accountID int64, t models.NumberSeriesType) error {
	_, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtext(?))", fmt.Sprintf("numbering:%d:%s", accountID, t))
	return err
}

type assignedNumber struct {
	Number, Period *string
	SeriesID       *int64
	Seq            *int
}

func (n assignedNumber) values() db.Values {
	return db.Values{"number": n.Number, "number_series_id": n.SeriesID, "number_period": n.Period, "number_seq": n.Seq}
}

type numberRequest struct {
	stored   assignedNumber
	except   int64
	wanted   *string
	seriesID validation.Sometimes[*int64]
	issuedOn date.Date
	draft    bool
}

func assignNumber(ctx context.Context, accountID int64, t models.NumberSeriesType, req numberRequest) (assignedNumber, error) {
	stored, wanted := req.stored, req.wanted
	seriesID := orStored(req.seriesID, stored.SeriesID)
	manual := wanted != nil && *wanted != "" && (stored.Number == nil || *wanted != *stored.Number)
	if seriesID != nil && (req.draft || (manual && t != models.SeriesExpense)) {
		if _, err := seriesFor(ctx, accountID, t, seriesID); err != nil {
			return assignedNumber{}, err
		}
	}
	switch {
	case manual:
		if err := lockNumbering(ctx, accountID, t); err != nil {
			return assignedNumber{}, err
		}
		if err := AssertNumberFree(ctx, accountID, t, *wanted, req.except); err != nil {
			return assignedNumber{}, err
		}
		return assignedNumber{Number: wanted, SeriesID: seriesID}, nil
	case req.draft:
		stored.SeriesID = seriesID
	case stored.Number == nil:
		if err := lockNumbering(ctx, accountID, t); err != nil {
			return assignedNumber{}, err
		}
		a, err := AllocateNumber(ctx, accountID, t, seriesID, req.issuedOn)
		if err != nil {
			return assignedNumber{}, err
		}
		return assignedNumber{Number: &a.Number, Period: &a.Period, SeriesID: &a.SeriesID, Seq: &a.Sequence}, nil
	}
	return stored, nil
}

func assignExpenseNumber(ctx context.Context, accountID int64, req numberRequest, issuing bool) (assignedNumber, error) {
	if issuing && req.stored.Number != nil {
		if req.wanted == nil || *req.wanted == "" {
			req.wanted = req.stored.Number
		}
		req.stored.Number = nil
	}
	n, err := assignNumber(ctx, accountID, models.SeriesExpense, req)
	if err != nil || req.draft || n.Seq != nil || n.Number == nil {
		return n, err
	}
	series, err := seriesFor(ctx, accountID, models.SeriesExpense, n.SeriesID)
	if err != nil {
		return assignedNumber{}, err
	}
	period, seq, ok := numbering.ParseNumber(series.Format, *n.Number, req.issuedOn)
	if ok {
		n.Period, n.Seq, n.SeriesID = &period, &seq, &series.ID
	} else if issuing {
		return assignedNumber{}, apierr.BadRequest("NUMBER_FORMAT_INVALID", "The number does not match the expense series.").On("number")
	}
	return n, nil
}

func AllocateNumber(ctx context.Context, accountID int64, t models.NumberSeriesType, seriesID *int64, issuedOn date.Date) (Allocation, error) {
	s, err := seriesFor(ctx, accountID, t, seriesID)
	if err != nil {
		return Allocation{}, err
	}
	return NextNumber(ctx, s, issuedOn)
}

func NextNumber(ctx context.Context, s models.NumberSeries, issuedOn date.Date) (Allocation, error) {
	period, err := numbering.Period(s.Format, issuedOn)
	if err != nil {
		return Allocation{}, err
	}
	last, err := lastSequence(ctx, s, period)
	if err != nil {
		return Allocation{}, err
	}
	max, err := numbering.MaxSequence(s.Format)
	if err != nil {
		return Allocation{}, err
	}

	for seq := last + 1; seq <= max; seq++ {
		number, err := numbering.Render(s.Format, issuedOn, seq)
		if err != nil {
			return Allocation{}, err
		}
		taken, err := NumberTaken(ctx, s.AccountID, s.Type, number, 0)
		if err != nil {
			return Allocation{}, err
		}
		if !taken {
			return Allocation{Number: number, SeriesID: s.ID, Period: period, Sequence: seq}, nil
		}
	}
	return Allocation{}, errSeriesFull
}

func AssertNumberFree(ctx context.Context, accountID int64, t models.NumberSeriesType, number string, except int64) error {
	taken, err := NumberTaken(ctx, accountID, t, number, except)
	if err != nil {
		return err
	}
	if taken {
		return errNumberTaken
	}
	return nil
}

func NumberTaken(ctx context.Context, accountID int64, t models.NumberSeriesType, number string, except int64) (bool, error) {
	numbered := numberedTables[t]
	query := db.Table(numbered.table).WhereEq("account_id", accountID).WhereEq("number", number).WhereNe("id", except)
	if numbered.types != nil {
		query = query.WhereIn("document_type", numbered.types)
	}
	return query.Exists(ctx)
}

func EnsureDefaultSeries(ctx context.Context, accountID int64) error {
	have, err := model.Query[models.NumberSeries]().WhereEq("account_id", accountID).Pluck[models.NumberSeriesType](ctx, "type")
	if err != nil {
		return err
	}

	for _, t := range models.NumberSeriesTypes {
		if slices.Contains(have, t) {
			continue
		}
		s := models.NumberSeries{AccountID: accountID, Type: t, Format: models.DefaultNumberFormats[t], IsDefault: true}
		if err := model.Create(ctx, &s); err != nil {
			return fmt.Errorf("default %s series: %w", t, err)
		}
	}
	return nil
}

func seriesFor(ctx context.Context, accountID int64, t models.NumberSeriesType, seriesID *int64) (models.NumberSeries, error) {
	if seriesID != nil {
		s, err := Find[models.NumberSeries](ctx, accountID, *seriesID)
		if err != nil {
			return models.NumberSeries{}, err
		}
		if s.Type != t {
			return models.NumberSeries{}, errSeriesType
		}
		return s, nil
	}

	if err := EnsureDefaultSeries(ctx, accountID); err != nil {
		return models.NumberSeries{}, err
	}
	return model.Query[models.NumberSeries]().WhereEq("account_id", accountID).WhereEq("type", t).WhereEq("is_default", true).First(ctx)
}

func lastSequence(ctx context.Context, s models.NumberSeries, period string) (int, error) {
	numbered := numberedTables[s.Type]
	last, err := db.Table(numbered.table).WhereEq("account_id", s.AccountID).WhereEq("number_series_id", s.ID).
		WhereEq("number_period", period).Max[*int](ctx, "number_seq")
	if err != nil || last == nil {
		return 0, err
	}
	return *last, nil
}

type NumberPreview struct {
	Number           string `json:"number"`
	PaymentReference string `json:"payment_reference"`
	SeriesID         int64  `json:"series_id"`
}

func PreviewNumber(ctx context.Context, accountID int64, t models.NumberSeriesType, seriesID *int64, issuedOn date.Date) (NumberPreview, error) {
	if issuedOn.IsZero() {
		issuedOn = models.Today(ctx)
	}
	a, err := AllocateNumber(ctx, accountID, t, seriesID, issuedOn)
	if err != nil {
		return NumberPreview{}, err
	}
	preview := NumberPreview{Number: a.Number, SeriesID: a.SeriesID}
	if CurrentCapabilities(ctx).AutomaticPaymentReference {
		preview.PaymentReference = numbering.PaymentReference(a.Number)
	}
	return preview, nil
}

func PreviewInvoiceNumber(ctx context.Context, accountID int64, t models.DocumentType, seriesID *int64, issuedOn date.Date) (NumberPreview, error) {
	return PreviewNumber(ctx, accountID, seriesTypeOf(t), seriesID, issuedOn)
}
