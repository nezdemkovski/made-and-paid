package actions

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/tax/countries/cz"
	"app/support/tax/countries/cz/incometax"
	"app/support/tax/country"
	"app/support/tax/decimal"
	"app/support/tax/reports"
)

type TaxSettingsForm struct {
	AccountingType             models.AccountingType   `json:"accounting_type"`
	FlatRate                   *int                    `json:"flat_rate"`
	FlatTaxBand                *models.FlatTaxBand     `json:"flat_tax_band"`
	OssMode                    models.OssMode          `json:"oss_mode"`
	TaxOffice                  *string                 `json:"tax_office"`
	MainActivity               *string                 `json:"main_activity"`
	DataBoxNumber              *string                 `json:"data_box_number"`
	Nationality                string                  `json:"nationality"`
	AccountingSoftware         *string                 `json:"accounting_software"`
	FiscalYearStartMonth       int                     `json:"fiscal_year_start_month"`
	TaxReturnUseBillingDetails bool                    `json:"tax_return_use_billing_details"`
	TaxReturnDetails           models.TaxReturnDetails `json:"tax_return_details"`
	TaxPreparer                models.TaxPreparer      `json:"tax_preparer"`
}

func (f *TaxSettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AccountingType, rule.Required, rule.In(models.AccountingTypes...)),
		rule.Field(&f.FlatRate, rule.In(models.FlatRates...)),
		rule.Field(&f.FlatTaxBand, rule.In(models.FlatTaxBands...)),
		rule.Field(&f.OssMode, rule.Required, rule.In(models.OssModes...)),
		rule.Field(&f.Nationality, rule.Required, rule.Size(2)),
		rule.Field(&f.FiscalYearStartMonth, rule.Required, rule.Between(1, 12)),
		rule.Field(&f.TaxOffice, rule.Max(255)),
		rule.Field(&f.MainActivity, rule.Max(255)),
		rule.Field(&f.DataBoxNumber, rule.Max(255)),
		rule.Field(&f.AccountingSoftware, rule.Max(255)),
	)
}

type TaxAdvancesForm struct {
	ReducedSocialInsurance   bool                `json:"reduced_social_insurance"`
	VoluntarySocialInsurance bool                `json:"voluntary_social_insurance"`
	EmploymentSocialBase     numeric.Decimal     `json:"employment_social_base"`
	EETOff                   bool                `json:"eet_off"`
	Advances                 []models.TaxAdvance `json:"advances"`
}

func (f *TaxAdvancesForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Advances, rule.Max(12)), rule.Field(&f.EmploymentSocialBase, rule.Min(0)))
}

type TaxDeductionsForm struct {
	Deductions              models.TaxDeductions `json:"deductions"`
	ApplyBasicDiscount      bool                 `json:"apply_basic_discount"`
	SpouseMonths            int                  `json:"spouse_months"`
	SpouseHandicappedMonths int                  `json:"spouse_handicapped_months"`
	Children                []models.TaxChild    `json:"children"`
}

func (f *TaxDeductionsForm) Rules() validation.Rules {
	remainingMonths := 12 - min(12, max(0, f.SpouseMonths))
	return validation.For(f,
		rule.Field(&f.SpouseMonths, rule.Between(0, 12)),
		rule.Field(&f.SpouseHandicappedMonths, rule.Between(0, remainingMonths)),
		rule.Field(&f.Children, rule.Max(20)),
	)
}

type TaxYearConstants struct {
	MinSocial            numeric.Decimal   `json:"min_social"`
	MinSocialBase        numeric.Decimal   `json:"min_social_base"`
	MinReducedSocial     *numeric.Decimal  `json:"min_reduced_social"`
	MinReducedSocialBase *numeric.Decimal  `json:"min_reduced_social_base"`
	MinHealth            numeric.Decimal   `json:"min_health"`
	BasicDiscount        numeric.Decimal   `json:"basic_discount"`
	SpouseDiscount       numeric.Decimal   `json:"spouse_discount"`
	SpouseIncomeLimit    numeric.Decimal   `json:"spouse_income_limit"`
	ChildBenefits        []numeric.Decimal `json:"child_benefits"`
	MortgageCap          numeric.Decimal   `json:"mortgage_cap"`
	MortgageCapAfter2021 numeric.Decimal   `json:"mortgage_cap_after_2021"`
	SavingsCap           numeric.Decimal   `json:"savings_cap"`
}

type SocialPrefill struct {
	FromMonth int             `json:"from_month"`
	Normal    numeric.Decimal `json:"normal"`
	Reduced   numeric.Decimal `json:"reduced"`
}

type TaxYearView struct {
	FlatTaxBand              *models.FlatTaxBand   `json:"flat_tax_band"`
	Year                     int                   `json:"year"`
	Years                    []int                 `json:"years"`
	FlatRate                 *int                  `json:"flat_rate"`
	AccountingType           models.AccountingType `json:"accounting_type"`
	ReducedSocialInsurance   bool                  `json:"reduced_social_insurance"`
	VoluntarySocialInsurance bool                  `json:"voluntary_social_insurance"`
	EmploymentSocialBase     numeric.Decimal       `json:"employment_social_base"`
	EETOff                   bool                  `json:"eet_off"`
	Advances                 []models.TaxAdvance   `json:"advances"`
	IncomeTaxMonths          []int                 `json:"income_tax_months"`
	SocialPrefill            []SocialPrefill       `json:"social_prefill"`
	Deductions               models.TaxDeductions  `json:"deductions"`
	ApplyBasicDiscount       bool                  `json:"apply_basic_discount"`
	SpouseMonths             int                   `json:"spouse_months"`
	SpouseHandicappedMonths  int                   `json:"spouse_handicapped_months"`
	Children                 []models.TaxChild     `json:"children"`
	Constants                TaxYearConstants      `json:"constants"`
}

type TaxEstimateRow struct {
	Kind         models.TaxKind  `json:"kind"`
	Due          numeric.Decimal `json:"due"`
	Paid         numeric.Decimal `json:"paid"`
	Balance      numeric.Decimal `json:"balance"`
	Owed         bool            `json:"owed"`
	Difference   numeric.Decimal `json:"difference"`
	Underpayment numeric.Decimal `json:"underpayment"`
	Underpaid    bool            `json:"underpaid"`
}

type TaxEstimate struct {
	Year            int                   `json:"year"`
	AccountingType  models.AccountingType `json:"accounting_type"`
	FlatRate        *int                  `json:"flat_rate"`
	AppliedFlatRate int                   `json:"applied_flat_rate"`
	Income          numeric.Decimal       `json:"income"`
	Expenses        numeric.Decimal       `json:"expenses"`
	Profit          numeric.Decimal       `json:"profit"`
	SideActivity    bool                  `json:"side_activity"`
	Rows            []TaxEstimateRow      `json:"rows"`
}

func TaxSettingsOf(ctx context.Context, accountID int64) (models.TaxSettings, error) {
	row, err := model.Query[models.TaxSettings]().WhereEq("account_id", accountID).First(ctx)
	if !db.IsNotFound(err) {
		return row, err
	}
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return row, err
	}
	row, _, err = model.FirstOrCreate[models.TaxSettings](ctx, db.Values{"account_id": accountID}, db.Values{
		"nationality": company.Country, "flat_rate": models.DefaultFlatRate,
		"tax_return_details": models.TaxReturnDetails{}, "tax_preparer": models.TaxPreparer{},
	})
	return row, err
}

func UpdateTaxSettings(ctx context.Context, accountID int64, f TaxSettingsForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if _, err := TaxSettingsOf(ctx, accountID); err != nil {
			return err
		}
		_, err := model.Query[models.TaxSettings]().WhereEq("account_id", accountID).Update(ctx, db.Values{
			"accounting_type": f.AccountingType, "flat_rate": f.FlatRate, "flat_tax_band": f.FlatTaxBand, "oss_mode": f.OssMode,
			"tax_office": f.TaxOffice, "main_activity": f.MainActivity, "data_box_number": f.DataBoxNumber,
			"nationality": f.Nationality, "accounting_software": f.AccountingSoftware, "fiscal_year_start_month": f.FiscalYearStartMonth,
			"tax_return_use_billing_details": f.TaxReturnUseBillingDetails, "tax_return_details": f.TaxReturnDetails,
			"tax_preparer": f.TaxPreparer,
		})
		return err
	})
}

var errTaxYearUnsupported = apierr.New(http.StatusUnprocessableEntity, "TAX_YEAR_UNSUPPORTED", "No income tax schedule for this year")

func taxYearRow(ctx context.Context, accountID int64, year int) (models.TaxYear, error) {
	if !incometax.Supported(year) {
		return models.TaxYear{}, errTaxYearUnsupported
	}
	row, _, err := model.FirstOrCreate[models.TaxYear](ctx, db.Values{"account_id": accountID, "year": year}, db.Values{
		"advances": []models.TaxAdvance{}, "deductions": models.EmptyTaxDeductions(),
		"children": []models.TaxChild{},
	})
	return row, err
}

func incomeTaxOf(ctx context.Context, accountID int64) (cz.IncomeTax, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return incomeTaxIn(company)
}

func incomeTaxIn(company models.Company) (cz.IncomeTax, error) {
	it, ok := country.Capability[cz.IncomeTax](documents.Registry(), company.Country)
	if !ok {
		return nil, ErrCountryUnsupported
	}
	return it, nil
}

func TaxYearOf(ctx context.Context, accountID int64, year int) (TaxYearView, error) {
	it, err := incomeTaxOf(ctx, accountID)
	if err != nil {
		return TaxYearView{}, err
	}
	info := it.IncomeTaxYear(year)
	if !slices.Contains(info.Years, year) {
		return TaxYearView{Year: year, Years: info.Years}, nil
	}
	settings, err := TaxSettingsOf(ctx, accountID)
	if err != nil {
		return TaxYearView{}, err
	}
	row, err := taxYearRow(ctx, accountID, year)
	if err != nil {
		return TaxYearView{}, err
	}
	d := info.Details
	view := TaxYearView{
		Year: year, Years: info.Years, FlatRate: settings.FlatRate, FlatTaxBand: settings.FlatTaxBand, AccountingType: settings.AccountingType,
		ReducedSocialInsurance: row.ReducedSocialInsurance, VoluntarySocialInsurance: row.VoluntarySocialInsurance, EmploymentSocialBase: row.EmploymentSocialBase, EETOff: row.EETOff, Advances: make([]models.TaxAdvance, 0, 12), IncomeTaxMonths: info.AdvanceMonths,
		Deductions: row.Deductions.V, ApplyBasicDiscount: row.ApplyBasicDiscount, SpouseMonths: row.SpouseMonths,
		SpouseHandicappedMonths: row.SpouseHandicappedMonths, Children: row.Children.V,
		Constants: TaxYearConstants{
			MinSocial: fromMoney(d.Minimums.Social), MinSocialBase: fromMoney(d.Minimums.SocialBase),
			MinReducedSocial: fromMoneyPtr(d.Minimums.ReducedSocial), MinReducedSocialBase: fromMoneyPtr(d.Minimums.ReducedSocialBase),
			MinHealth: fromMoney(d.Minimums.Health), BasicDiscount: fromMoney(d.BasicDiscount), SpouseDiscount: fromMoney(d.SpouseDiscount),
			SpouseIncomeLimit: fromMoney(d.SpouseIncomeLimit), ChildBenefits: make([]numeric.Decimal, 0, len(d.ChildBenefits)),
			MortgageCap: fromMoney(d.MortgageCap), MortgageCapAfter2021: fromMoney(d.MortgageCapAfter2021), SavingsCap: fromMoney(d.SavingsCap),
		},
	}
	for _, period := range d.SocialAdvancePeriods {
		view.SocialPrefill = append(view.SocialPrefill, SocialPrefill{
			FromMonth: period.FromMonth, Normal: fromMoney(period.Normal), Reduced: fromMoney(period.Reduced),
		})
	}
	for _, b := range d.ChildBenefits {
		view.Constants.ChildBenefits = append(view.Constants.ChildBenefits, fromMoney(b))
	}
	byMonth := map[int]models.TaxAdvance{}
	for _, a := range row.Advances.V {
		byMonth[a.Month] = a
	}
	for m := 1; m <= 12; m++ {
		a, ok := byMonth[m]
		if !ok {
			zero := numeric.FromInt(0)
			a = models.TaxAdvance{Month: m, Social: zero, Health: zero, IncomeTax: zero}
		}
		view.Advances = append(view.Advances, a)
	}
	return view, nil
}

func SaveTaxAdvances(ctx context.Context, accountID int64, year int, f TaxAdvancesForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		it, err := incomeTaxOf(ctx, accountID)
		if err != nil {
			return err
		}
		info := it.IncomeTaxYear(year)
		if _, err := taxYearRow(ctx, accountID, year); err != nil {
			return err
		}
		advances := make([]models.TaxAdvance, 0, len(f.Advances))
		for _, a := range f.Advances {
			if !slices.Contains(info.AdvanceMonths, a.Month) {
				a.IncomeTax = numeric.FromInt(0)
			}
			advances = append(advances, a)
		}
		slices.SortStableFunc(advances, func(a, b models.TaxAdvance) int { return a.Month - b.Month })
		_, err = model.Query[models.TaxYear]().WhereEq("account_id", accountID).WhereEq("year", year).Update(ctx, db.Values{
			"reduced_social_insurance": f.ReducedSocialInsurance, "advances": advances,
			"voluntary_social_insurance": f.VoluntarySocialInsurance, "employment_social_base": f.EmploymentSocialBase, "eet_off": f.EETOff,
		})
		return err
	})
}

func positive(list []numeric.Decimal) []numeric.Decimal {
	out := []numeric.Decimal{}
	for _, v := range list {
		if v.Sign() > 0 {
			out = append(out, v)
		}
	}
	return out
}

func SaveTaxDeductions(ctx context.Context, accountID int64, year int, f TaxDeductionsForm) error {
	return changeAccountData(ctx, accountID, func(ctx context.Context) error {
		if _, err := taxYearRow(ctx, accountID, year); err != nil {
			return err
		}
		d := f.Deductions
		deductions := models.TaxDeductions{
			Gifts: positive(d.Gifts), Pension: positive(d.Pension), LifeInsurance: positive(d.LifeInsurance),
			LongTermCare: positive(d.LongTermCare), Investment: positive(d.Investment), Mortgages: []models.TaxMortgage{},
		}
		for _, m := range d.Mortgages {
			if m.Amount.Sign() > 0 {
				deductions.Mortgages = append(deductions.Mortgages, m)
			}
		}
		children := append([]models.TaxChild{}, f.Children...)
		_, err := model.Query[models.TaxYear]().WhereEq("account_id", accountID).WhereEq("year", year).Update(ctx, db.Values{
			"deductions": deductions, "apply_basic_discount": f.ApplyBasicDiscount, "spouse_months": f.SpouseMonths,
			"spouse_handicapped_months": f.SpouseHandicappedMonths, "children": children,
		})
		return err
	})
}

func incomeTaxSettingsOf(s models.TaxSettings, y models.TaxYear) cz.IncomeTaxSettings {
	d := y.Deductions.V
	out := cz.IncomeTaxSettings{
		AccountingType: incometax.AccountingType(s.AccountingType), FlatRate: s.FlatRate,
		FlatTaxBand:            incometax.FlatTaxBand(ValueOr(s.FlatTaxBand, "")),
		ReducedSocialInsurance: y.ReducedSocialInsurance, VoluntarySocialInsurance: y.VoluntarySocialInsurance,
		EmploymentSocialBase: toMoney(y.EmploymentSocialBase), EETOff: y.EETOff,
		ApplyBasicDiscount: y.ApplyBasicDiscount, SpouseMonths: y.SpouseMonths, SpouseHandicappedMonths: y.SpouseHandicappedMonths,
		Deductions: incometax.Deductions{
			Gifts: toMoneys(d.Gifts), Pension: toMoneys(d.Pension), LifeInsurance: toMoneys(d.LifeInsurance),
			LongTermCare: toMoneys(d.LongTermCare), Investment: toMoneys(d.Investment),
			Mortgages: make([]incometax.Mortgage, 0, len(d.Mortgages)),
		},
	}
	for _, a := range y.Advances.V {
		out.Advances = append(out.Advances, incometax.Advance{
			Month: a.Month, Social: toMoney(a.Social), Health: toMoney(a.Health), IncomeTax: toMoney(a.IncomeTax),
			SideActivity: a.SideActivity, Inactive: a.Inactive, InsuredLeave: a.InsuredLeave,
		})
	}
	for _, m := range d.Mortgages {
		out.Deductions.Mortgages = append(out.Deductions.Mortgages, incometax.Mortgage{
			Amount: toMoney(m.Amount), Months: m.Months, AcquiredAfter2021: m.AcquiredAfter2021,
		})
	}
	for _, c := range y.Children.V {
		out.Children = append(out.Children, incometax.Child(c))
	}
	return out
}

func toMoneys(list []numeric.Decimal) []decimal.Money {
	if list == nil {
		return nil
	}
	out := make([]decimal.Money, 0, len(list))
	for _, v := range list {
		out = append(out, toMoney(v))
	}
	return out
}

func TaxEstimateOf(ctx context.Context, accountID int64, year int) (TaxEstimate, error) {
	company, err := CompanyOf(ctx, accountID)
	if err != nil {
		return TaxEstimate{}, err
	}
	it, err := incomeTaxIn(company)
	if err != nil {
		return TaxEstimate{}, err
	}
	if !incometax.Supported(year) {
		return TaxEstimate{}, errTaxYearUnsupported
	}
	settings, err := model.Query[models.TaxSettings]().WhereEq("account_id", accountID).First(ctx)
	if db.IsNotFound(err) {
		settings = models.TaxSettings{AccountingType: models.AccountingFlatRate, FlatRate: new(models.DefaultFlatRate)}
	} else if err != nil {
		return TaxEstimate{}, err
	}
	row, err := model.Query[models.TaxYear]().WhereEq("account_id", accountID).WhereEq("year", year).First(ctx)
	if db.IsNotFound(err) {
		row = models.TaxYear{ApplyBasicDiscount: true, EmploymentSocialBase: numeric.FromInt(0)}
	} else if err != nil {
		return TaxEstimate{}, err
	}
	today := models.Today(ctx)
	months := int(today.Month)
	switch {
	case year < today.Year:
		months = 12
	case year > today.Year:
		months = 0
	}
	from, to := fmt.Sprintf("%d-01-01", year), fmt.Sprintf("%d-12-31", year)

	accrual := settings.AccountingType == models.AccountingDoubleEntry
	basis := models.ReportPaid
	if accrual {
		basis = models.ReportIssued
	}
	opts := ReportOptions{Basis: basis, Vat: reportVatOf(company)}
	scope := ledgerScope{Span: reports.Span{From: from, To: to}, Group: dailyTotals}
	entries, err := incomeEntries(ctx, accountID, opts, scope)
	if err != nil {
		return TaxEstimate{}, err
	}
	through := min(to, today.String())
	input := country.IncomeTaxInput[cz.IncomeTaxSettings]{
		Year: year, Months: months, CurrentIncome: []decimal.Money{}, CurrentExpenses: []decimal.Money{},
		Settings: incomeTaxSettingsOf(settings, row),
	}
	for _, e := range entries {
		input.Income = append(input.Income, e.Amount)
		if e.Date <= through {
			input.CurrentIncome = append(input.CurrentIncome, e.Amount)
		}
	}
	opts.Vat = models.ReportWithVat
	expenses, err := expenseEntries(ctx, accountID, opts, scope)
	if err != nil {
		return TaxEstimate{}, err
	}
	for _, e := range expenses {
		amount := e.Amount
		input.Expenses = append(input.Expenses, amount)
		if e.Date <= through {
			input.CurrentExpenses = append(input.CurrentExpenses, amount)
		}
	}
	est, err := it.EstimateIncomeTax(input)
	if err != nil {
		return TaxEstimate{}, err
	}
	details := est.Details
	out := TaxEstimate{
		Year: year, AccountingType: settings.AccountingType, FlatRate: settings.FlatRate, AppliedFlatRate: details.AppliedFlatRate,
		Income: fromMoney(est.Income), Expenses: fromMoney(est.Expenses), Profit: fromMoney(est.Profit), SideActivity: details.SideActivity,
		Rows: make([]TaxEstimateRow, 0, len(est.Rows)),
	}
	for _, r := range est.Rows {
		out.Rows = append(out.Rows, TaxEstimateRow{
			Kind: models.TaxKind(r.Kind), Due: fromMoney(r.Due), Paid: fromMoney(r.Paid), Balance: fromMoney(r.Balance),
			Owed: r.Balance.IsPositive(), Difference: fromMoney(r.Difference), Underpayment: fromMoney(r.Underpayment),
			Underpaid: r.Underpayment.IsPositive(),
		})
	}
	return out, nil
}
