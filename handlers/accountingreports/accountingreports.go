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

func period(r *web.Request) (Period, error) {
	today := models.Today(r)
	p := Period{Year: vatreport.Year, Month: int(today.Month), Months: 1}
	if today.Year > vatreport.Year {
		p.Month = 12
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
	props := inertia.Props{"payer": company.VatPayer()}
	if actions.CurrentCapabilities(r).SupportsReport(country.GermanVATWorksheet) && models.Today(r).Year >= vatreport.Year {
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
	}
	if !company.VatPayer() && actions.SupportsAnnualTurnover(r) {
		progress, err := actions.AnnualTurnover(r, id, min(vatreport.Year, models.Today(r).Year))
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
