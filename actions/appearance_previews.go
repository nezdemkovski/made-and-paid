package actions

import (
	"context"
	"errors"
	"fmt"

	"github.com/invopop/gobl/l10n"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/numeric"
	"go.laravel.com/view"

	"app/languages"
	"app/models"
	"app/support/documents"
)

var errPreviewRendered = errors.New("appearance preview rendered")

func AppearancePreviewHTML(ctx context.Context, accountID int64, f AppearanceForm) ([]byte, error) {
	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	rate := documentDefaultsFrom(dc.company, dc.settings).VatRate.Percent()
	draft := true
	sample := languages.In(ctx, dc.settings.Language.Tag())
	first, second := lang.Get(sample, "documents.sampleLines.first"), lang.Get(sample, "documents.sampleLines.second")
	form := InvoiceForm{Draft: &draft, Currency: dc.local, IssuedOn: models.Today(ctx), Lines: []models.DocumentLine{
		{Name: first, Quantity: numeric.FromInt(10), UnitName: "h", UnitPrice: numeric.FromInt(550), VatRate: rate},
		{Name: second, Quantity: numeric.FromInt(2), UnitName: "h", UnitPrice: numeric.FromInt(550), VatRate: rate},
	}}
	var html []byte
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := SaveAppearance(ctx, accountID, f); err != nil {
			return err
		}
		look, err := AppearanceOf(ctx, accountID)
		if err != nil {
			return err
		}
		id, err := insertInvoice(ctx, accountID, form, nil, invoiceCreated)
		if err != nil {
			return err
		}
		i, err := Find[models.Invoice](ctx, accountID, id)
		if err != nil {
			return err
		}
		number := fmt.Sprintf("%d-0008", i.IssuedOn.Year)
		i.Draft, i.Number, i.Theme = false, &number, look.Theme
		if CapabilitiesFor(dc.company.Country).AutomaticPaymentReference {
			reference := fmt.Sprintf("%d0008", i.IssuedOn.Year)
			i.PaymentReference = &reference
		}
		i.Client.V = sampleClient(dc.company.Country)
		if html, err = invoiceHTMLWith(ctx, i, look, nil); err != nil {
			return err
		}
		return errPreviewRendered
	})
	if errors.Is(err, errPreviewRendered) {
		return html, nil
	}
	return nil, err
}

func sampleClient(country string) models.PartySnapshot {
	if country != l10n.CZ.String() {
		return models.PartySnapshot{Name: "Example Studio", Country: &country}
	}
	text := func(s string) *string { return &s }
	return models.PartySnapshot{
		Name: "Firma s.r.o.", Street: text("Zatočená 19/1"), City: text("Praha"), Zip: text("131 00"), Country: &country,
		Identities: WithRegistration(country, nil, "12345678"), VatNo: text("CZ12345678"),
	}
}

type ThemeOption struct {
	models.ThemeDesign
	Sample string `json:"sample"`
}

func ThemeOptions(ctx context.Context, accountID int64) ([]ThemeOption, error) {
	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	options := make([]ThemeOption, 0, len(models.ThemeDesigns))
	for _, design := range models.ThemeDesigns {
		page := documents.ThemeSample(ctx, design, dc.settings.Language, dc.local, today)
		html, err := view.Render(languages.In(ctx, dc.settings.Language.Tag()), page.View(), page)
		if err != nil {
			return nil, err
		}
		options = append(options, ThemeOption{ThemeDesign: design, Sample: string(html)})
	}
	return options, nil
}
