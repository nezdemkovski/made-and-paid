package cz

import (
	"app/support/tax/countries/cz/incometax"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

type IncomeTax = country.IncomeTax[IncomeTaxSettings, EstimateDetails, incometax.YearInfo]

const settingsPath = "settings"

var accountingTypes = map[incometax.AccountingType]bool{
	incometax.FlatTax: true, incometax.FlatRate: true, incometax.SingleEntry: true, incometax.DoubleEntry: true,
}

type IncomeTaxSettings struct {
	AccountingType           incometax.AccountingType
	FlatRate                 *int
	FlatTaxBand              incometax.FlatTaxBand
	ReducedSocialInsurance   bool
	VoluntarySocialInsurance bool
	EmploymentSocialBase     decimal.Money
	EETOff                   bool
	Advances                 []incometax.Advance
	Deductions               incometax.Deductions
	ApplyBasicDiscount       bool
	SpouseMonths             int
	SpouseHandicappedMonths  int
	Children                 []incometax.Child
}

type EstimateDetails struct {
	SideActivity    bool
	AppliedFlatRate int
}

func (s IncomeTaxSettings) validate() error {
	if !accountingTypes[s.AccountingType] {
		return &country.InputError{
			Location: settingsPath + ".accountingType", Message: "expected flat_tax, flat_rate, single_entry or double_entry",
			Value: s.AccountingType,
		}
	}
	return nil
}

func estimateOptions(in country.IncomeTaxInput[IncomeTaxSettings]) incometax.EstimateOptions {
	s := in.Settings
	return incometax.EstimateOptions{
		Person: incometax.Person{
			Year: in.Year, ApplyBasicDiscount: s.ApplyBasicDiscount, SpouseMonths: s.SpouseMonths,
			SpouseHandicappedMonths: s.SpouseHandicappedMonths, Children: s.Children,
		},
		Months: in.Months, AccountingType: s.AccountingType, FlatRate: s.FlatRate,
		FlatTaxBand: s.FlatTaxBand, Income: in.Income, Expenses: in.Expenses,
		CurrentIncome: in.CurrentIncome, CurrentExpenses: in.CurrentExpenses,
		ReducedSocialInsurance: s.ReducedSocialInsurance, VoluntarySocialInsurance: s.VoluntarySocialInsurance,
		EmploymentSocialBase: s.EmploymentSocialBase, EETOff: s.EETOff, Advances: s.Advances, Deductions: s.Deductions,
	}
}
