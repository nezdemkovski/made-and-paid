package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/tax/country"
)

type VATSettlementForm struct {
	Period        string `json:"period"`
	Clear         bool   `json:"clear"`
	Coefficient   *int   `json:"coefficient"`
	PreviousBase  *int64 `json:"previous_base"`
	PreviousClaim *int64 `json:"previous_claim"`
	Adjustment    *int64 `json:"adjustment"`
}

func (f *VATSettlementForm) Rules() validation.Rules {
	const maxAmount = 99_999_999_999_999
	return validation.For(f, rule.Field(&f.Period, rule.Required), rule.Field(&f.Coefficient, rule.Required, rule.Between(0, 100)), rule.Field(&f.PreviousBase, rule.Required, rule.Between(-maxAmount, maxAmount)), rule.Field(&f.PreviousClaim, rule.Required, rule.Between(-maxAmount, maxAmount)), rule.Field(&f.Adjustment, rule.Required, rule.Between(-maxAmount, maxAmount)))
}

func (p VatPeriod) yearEnd() bool {
	return p.Month != nil && *p.Month == monthsInVat || p.Quarter != nil && *p.Quarter == quarters
}

func SaveVATSettlement(ctx context.Context, accountID int64, year int, f VATSettlementForm) error {
	filings, company, err := vatFilings(ctx, accountID)
	if err != nil {
		return err
	}
	period, err := ParseVatPeriod(year, f.Period)
	if err != nil || !period.yearEnd() || !company.VatPayer() || period.From > models.Today(ctx).String() {
		return errVatPeriodInvalid.On("period")
	}
	docs, err := vatDocuments(ctx, accountID, period.From, period.To)
	if err != nil {
		return err
	}
	eligible, _ := eligibleVATDocuments(filings, docs)
	if filingInput(eligible, false).IdentifiedPerson {
		return errVatPeriodInvalid.On("period")
	}
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if f.Clear {
			_, err := db.Table("vat_settlements").WhereEq("account_id", accountID).WhereEq("year", year).WhereEq("period", period.Code()).Delete(ctx)
			return err
		}
		_, err := db.Table("vat_settlements").Upsert(ctx, []db.Values{{"account_id": accountID, "year": year, "period": period.Code(), "coefficient": *f.Coefficient, "previous_base": *f.PreviousBase, "previous_claim": *f.PreviousClaim, "adjustment": *f.Adjustment}}, []string{"account_id", "year", "period"}, []string{"coefficient", "previous_base", "previous_claim", "adjustment"})
		return err
	})
}

type vatAdjustments struct {
	supplements map[string]*country.VATSupplement
	cars        []country.VATDocument
	refunds     monthlyTravellerRefunds
	settlements map[string]*country.VATSettlement
}

func vatAdjustmentsOf(ctx context.Context, accountID int64, year int) (vatAdjustments, error) {
	refunds, err := travellerRefundsOf(ctx, accountID, year)
	if err != nil {
		return vatAdjustments{}, err
	}
	rows, err := db.Select[struct {
		Period string `db:"period"`
		country.VATSettlement
	}](ctx, "select period,coefficient,previous_base,previous_claim,adjustment from vat_settlements where account_id=? and year=?", accountID, year)
	out := vatAdjustments{refunds: refunds, settlements: make(map[string]*country.VATSettlement)}
	for _, row := range rows {
		out.settlements[row.Period] = &row.VATSettlement
	}
	if err != nil {
		return out, err
	}
	out.supplements, err = vatSupplementsOf(ctx, accountID, year)
	if err != nil {
		return out, err
	}
	out.cars, err = commissionedCars(ctx, accountID, year)
	return out, err
}

func (a vatAdjustments) apply(p VatPeriod, in *country.VATFilingsInput) {
	if !in.IdentifiedPerson {
		in.TravellerRefunds = a.refunds.forPeriod(p)
		in.Supplement = a.supplements[p.Code()]
		in.Settlement = a.settlements[p.Code()]
		in.CommissionedCars = p.documents(a.cars)
	}
}
