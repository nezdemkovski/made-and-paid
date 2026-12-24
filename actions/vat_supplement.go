package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/tax/country"
)

type VATSupplementForm struct {
	Period             string `json:"period"`
	Clear              bool   `json:"clear"`
	ImportStandardBase *int64 `json:"import_standard_base"`
	ImportStandardTax  *int64 `json:"import_standard_tax"`
	ImportReducedBase  *int64 `json:"import_reduced_base"`
	ImportReducedTax   *int64 `json:"import_reduced_tax"`
	VehicleBase        *int64 `json:"vehicle_base"`
	VehicleTax         *int64 `json:"vehicle_tax"`
	AdditionalTax      *int64 `json:"additional_tax"`
	CustomsBase        *int64 `json:"customs_base"`
	CustomsClaim       *int64 `json:"customs_claim"`
	StandardBase       *int64 `json:"standard_base"`
	StandardClaim      *int64 `json:"standard_claim"`
	ReducedBase        *int64 `json:"reduced_base"`
	ReducedClaim       *int64 `json:"reduced_claim"`
	Correction         *int64 `json:"correction"`
	AssetChange        *int64 `json:"asset_change"`
}

func (f *VATSupplementForm) Rules() validation.Rules {
	const maxAmount = 99_999_999_999_999
	return validation.For(f, rule.Field(&f.Period, rule.Required), rule.Field(&f.ImportStandardBase, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.ImportStandardTax, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.ImportReducedBase, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.ImportReducedTax, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.VehicleBase, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.VehicleTax, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.AdditionalTax, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.CustomsBase, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.CustomsClaim, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.StandardBase, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.StandardClaim, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.ReducedBase, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.ReducedClaim, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.Correction, rule.Required, rule.Between(-maxAmount, maxAmount)),
		rule.Field(&f.AssetChange, rule.Required, rule.Between(-maxAmount, maxAmount)))
}

func SaveVATSupplement(ctx context.Context, accountID int64, year int, f VATSupplementForm) error {
	filings, company, err := vatFilings(ctx, accountID)
	if err != nil {
		return err
	}
	period, err := ParseVatPeriod(year, f.Period)
	if err != nil || !company.VatPayer() || year != 2026 || period.From > models.Today(ctx).String() {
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
			_, err := db.Table("vat_supplements").WhereEq("account_id", accountID).WhereEq("year", year).WhereEq("period", period.Code()).Delete(ctx)
			return err
		}
		_, err := db.Table("vat_supplements").Upsert(ctx, []db.Values{{"account_id": accountID, "year": year, "period": period.Code(), "import_standard_base": *f.ImportStandardBase,
			"import_standard_tax": *f.ImportStandardTax,
			"import_reduced_base": *f.ImportReducedBase,
			"import_reduced_tax":  *f.ImportReducedTax,
			"vehicle_base":        *f.VehicleBase,
			"vehicle_tax":         *f.VehicleTax,
			"additional_tax":      *f.AdditionalTax,
			"customs_base":        *f.CustomsBase,
			"customs_claim":       *f.CustomsClaim,
			"standard_base":       *f.StandardBase,
			"standard_claim":      *f.StandardClaim,
			"reduced_base":        *f.ReducedBase,
			"reduced_claim":       *f.ReducedClaim,
			"correction":          *f.Correction,
			"asset_change":        *f.AssetChange}}, []string{"account_id", "year", "period"}, []string{"import_standard_base", "import_standard_tax", "import_reduced_base", "import_reduced_tax", "vehicle_base", "vehicle_tax", "additional_tax", "customs_base", "customs_claim", "standard_base", "standard_claim", "reduced_base", "reduced_claim", "correction", "asset_change"})
		return err
	})
}

func vatSupplementsOf(ctx context.Context, accountID int64, year int) (map[string]*country.VATSupplement, error) {
	rows, err := db.Select[struct {
		Period string `db:"period"`
		country.VATSupplement
	}](ctx, "select period,import_standard_base,import_standard_tax,import_reduced_base,import_reduced_tax,vehicle_base,vehicle_tax,additional_tax,customs_base,customs_claim,standard_base,standard_claim,reduced_base,reduced_claim,correction,asset_change from vat_supplements where account_id=? and year=?", accountID, year)
	out := make(map[string]*country.VATSupplement)
	for _, row := range rows {
		out[row.Period] = &row.VATSupplement
	}
	return out, err
}
