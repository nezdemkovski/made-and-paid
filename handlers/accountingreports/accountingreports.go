package accountingreports

import (
	"bytes"
	"encoding/json"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/apierr"
	"app/support/tax/countries/de/accounting"
	"app/support/tax/countries/de/vatreport"
	"app/support/tax/country"
)

type Period struct {
	Year   int  `json:"year"`
	Month  int  `json:"month"`
	Months int  `json:"months"`
	Cash   bool `json:"cash"`
}

type Export struct {
	Year    int    `json:"year"`
	Month   int    `json:"month"`
	Chart   string `json:"chart"`
	Advisor string `json:"advisor"`
	Client  string `json:"client"`
}

type ExportYear struct {
	Year int  `json:"year"`
	Form bool `json:"form"`
}

func period(r *web.Request) (Period, error) {
	today := models.Today(r)
	p := Period{Months: 1}
	if years := vatreport.ReturnYears(today.Year); len(years) > 0 {
		p.Year, p.Month = years[0], 12
		if p.Year == today.Year {
			p.Month = int(today.Month)
		}
	}
	if err := r.QueryInto(&p); err != nil {
		return p, err
	}
	if !(vatreport.Period{Year: p.Year, Month: p.Month, Months: p.Months}).Valid() || p.Year > today.Year || p.Year == today.Year && p.Month > int(today.Month) {
		return p, apierr.BadRequest("GERMAN_ACCOUNTING_PERIOD", "Select a supported reporting period.")
	}
	return p, nil
}

func Index(r *web.Request) *web.Response {
	id := models.CurrentAccountID(r)
	company, err := actions.CompanyOf(r, id)
	if err != nil {
		return web.Fail(err)
	}
	today := models.Today(r)
	exports := []ExportYear{}
	for _, year := range accounting.Through(today.Year) {
		exports = append(exports, ExportYear{year, accounting.Years[year].Lines != nil})
	}
	props := inertia.Props{"payer": company.VatPayer(), "exportYears": exports}
	if years := vatreport.ReturnYears(today.Year); actions.CurrentCapabilities(r).SupportsReport(country.GermanVATWorksheet) && len(years) > 0 {
		p, err := period(r)
		if err != nil {
			return web.Fail(err)
		}
		p.Cash = p.Cash && company.VatPayer()
		report, err := actions.GermanVATForCompany(r, company, p.Year, p.Month, p.Months, p.Cash)
		if err != nil {
			return web.Fail(err)
		}
		props["period"] = p
		props["vat"] = report
		props["vatYears"] = years
	}
	if year, ok := vatreport.LatestTurnoverYear(today.Year); ok && !company.VatPayer() && actions.SupportsAnnualTurnover(r) {
		progress, err := actions.AnnualTurnover(r, id, year)
		if err != nil {
			return web.Fail(err)
		}
		props["annualTurnover"] = progress
	}
	return inertia.Render("Reports/Accounting", props)
}

func VAT(r *web.Request) *web.Response {
	id := models.CurrentAccountID(r)
	company, err := actions.CompanyOf(r, id)
	if err != nil {
		return web.Fail(err)
	}
	p, err := period(r)
	if err != nil {
		return web.Fail(err)
	}
	p.Cash = p.Cash && company.VatPayer()
	report, err := actions.GermanVATForCompany(r, company, p.Year, p.Month, p.Months, p.Cash)
	if err != nil {
		return web.Fail(err)
	}
	data, err := json.MarshalIndent(struct {
		Period Period           `json:"period"`
		Report vatreport.Report `json:"worksheet"`
	}{p, report}, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	return attachment(fmt.Sprintf("UStVA-ZM-%d-%02d-%dm-draft.json", p.Year, p.Month, p.Months), data)
}

func DATEV(r *web.Request) *web.Response {
	q, err := r.Query[Export]()
	if err != nil {
		return web.Fail(err)
	}
	data, err := actions.GermanDATEV(r, models.CurrentAccountID(r), q.Year, q.Month, q.Chart, q.Advisor, q.Client)
	if err != nil {
		return web.Fail(err)
	}
	return attachment(fmt.Sprintf("DATEV-%d-%02d.zip", q.Year, q.Month), data)
}

func EUR(r *web.Request) *web.Response {
	q, err := r.Query[Export]()
	if err != nil {
		return web.Fail(err)
	}
	data, err := actions.GermanEUR(r, models.CurrentAccountID(r), q.Year)
	if err != nil {
		return web.Fail(err)
	}
	return attachment(fmt.Sprintf("Anlage-EUER-%d.zip", q.Year), data)
}

func attachment(name string, data []byte) *web.Response {
	return web.Attachment(name, bytes.NewReader(data)).WithHeader("Cache-Control", "private, no-store")
}
