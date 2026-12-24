package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/reportquery"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

const firstTurnoverAdjustmentYear = 2025

type TurnoverAdjustment struct {
	Amount numeric.Decimal `json:"amount"`
	Note   string          `json:"note"`
}

type TurnoverAdjustmentForm struct {
	Year   int              `json:"year"`
	Amount *numeric.Decimal `json:"amount"`
	Note   string           `json:"note"`
}

func (f *TurnoverAdjustmentForm) Rules() validation.Rules {
	const maxAmount = 99_999_999_999_999
	f.Note = strings.TrimSpace(f.Note)
	return validation.For(f,
		rule.Field(&f.Year, rule.Between(firstTurnoverAdjustmentYear, models.MaxYear)),
		rule.Field(&f.Amount, rule.Required, rule.Between(-maxAmount, maxAmount), rule.DecimalBetween(0, 2)),
		rule.Field(&f.Note, rule.When(f.Amount != nil && !f.Amount.IsZero(), rule.Required), rule.Max(500)),
	)
}

func SaveTurnoverAdjustment(ctx context.Context, accountID int64, f TurnoverAdjustmentForm) error {
	if !CurrentCapabilities(ctx).VATThreshold {
		return ErrCountryUnsupported
	}
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if f.Amount.IsZero() {
			_, err := db.Table("vat_turnover_adjustments").WhereEq("account_id", accountID).WhereEq("year", f.Year).Delete(ctx)
			return err
		}
		_, err := db.Table("vat_turnover_adjustments").Upsert(ctx, []db.Values{{"account_id": accountID, "year": f.Year, "amount": *f.Amount, "note": f.Note}}, []string{"account_id", "year"}, []string{"amount", "note"})
		return err
	})
}

func turnoverQuery(accountID int64, year int) *db.Query {
	q := db.Table("invoices as i").WhereEq("i.account_id", accountID).WhereRaw(liveInvoice)
	return reportquery.TurnoverInvoices(q, year)
}

func turnoverOf(ctx context.Context, accountID int64, company models.Company, year int) (Turnover, error) {
	settings, err := reportPreferences(ctx, accountID)
	if err != nil {
		return Turnover{}, err
	}
	rows, err := reportquery.TurnoverGroups(turnoverQuery(accountID, year), company.Country).Get[struct {
		Class         *reports.TurnoverClass `db:"vat_turnover_class"`
		Documents     int                    `db:"documents"`
		ExcludedPart  string                 `db:"excluded_part"`
		Amount        string                 `db:"amount"`
		ReverseCharge bool                   `db:"reverse_charge"`
		Abroad        bool                   `db:"abroad"`
	}](ctx)
	if err != nil {
		return Turnover{}, err
	}
	opts := reports.TurnoverOptions{Limit: toMoney(settings.VatTurnoverLimit)}
	var adjustment *TurnoverAdjustment
	row, err := db.Table("vat_turnover_adjustments").Select("amount", "note").WhereEq("account_id", accountID).WhereEq("year", year).First[TurnoverAdjustment](ctx)
	if err == nil {
		adjustment = &row
		opts.Adjustment = toMoney(row.Amount)
	} else if !db.IsNotFound(err) {
		return Turnover{}, err
	}
	for _, r := range rows {
		opts.Rows = append(opts.Rows, reports.TurnoverRow{
			Class: r.Class, ExcludedPart: decimal.NewMoney(decimal.MustParse(r.ExcludedPart)), Documents: r.Documents, Amount: decimal.NewMoney(decimal.MustParse(r.Amount)), ReverseCharge: r.ReverseCharge, Abroad: r.Abroad,
		})
	}
	t := reports.Turnover(opts)
	return Turnover{AdjustmentAvailable: year >= firstTurnoverAdjustmentYear && year <= models.MaxYear, Adjustment: adjustment,
		Confirmed: fromMoney(t.Confirmed), Provisional: fromMoney(t.Provisional), Unreviewed: fromMoney(t.Unreviewed), UnreviewedCount: t.UnreviewedCount,
		Amount: fromMoney(t.Amount), Exceeded: t.Exceeded, Share: fromMoney(t.Share), Total: fromMoney(t.Total),
		ReverseCharge: fromMoney(t.ReverseCharge), Abroad: fromMoney(t.Abroad),
		Limit: settings.VatTurnoverLimit, HardLimit: settings.VatTurnoverHardLimit,
	}, nil
}

func VatThresholdInvoicesOf(ctx context.Context, accountID int64, year int, list models.VatThresholdList, page pagination.Page) (VatThresholdInvoices, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return VatThresholdInvoices{}, err
	}
	q := turnoverQuery(accountID, year)
	turnover, err := turnoverOf(ctx, accountID, company, year)
	if err != nil {
		return VatThresholdInvoices{}, err
	}
	out := VatThresholdInvoices{Year: year, List: list, Total: turnover.Amount}
	switch list {
	case models.ThresholdTotalInvoices:
		out.Total = turnover.Total
	case models.ThresholdUnreviewed:
		out.Total = turnover.Unreviewed
		q = q.WhereNull("i.vat_turnover_class")
	default:
		out.AdjustmentAvailable = turnover.AdjustmentAvailable
		out.Adjustment = turnover.Adjustment
		q = q.WhereRaw("(i.vat_turnover_class = ? or (i.vat_turnover_class is null and not i.transferred_tax_liability))", reports.TurnoverIncluded)
	}
	invoices := model.Query[models.Invoice]().WhereEq("account_id", accountID).WhereIn("id", q.Select("i.id")).
		OrderByDesc("issued_on").OrderByDesc("id")
	out.Invoices, err = PaginateInvoices(ctx, invoices, page)
	if err != nil {
		return VatThresholdInvoices{}, err
	}
	return out, nil
}
