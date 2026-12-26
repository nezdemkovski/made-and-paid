package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/documents"
)

func AppearanceOf(ctx context.Context, accountID int64) (models.Appearance, error) {
	d := models.DefaultAppearance(accountID)
	row, _, err := model.FirstOrCreate[models.Appearance](ctx, db.Values{"account_id": accountID}, db.Values{
		"theme": d.Theme, "theme_color": d.ThemeColor, "show_qr": d.ShowQr, "header_cover": d.HeaderCover,
		"condensed_lines": d.CondensedLines, "supplier_title": d.SupplierTitle, "invoice_qr_message": d.InvoiceQrMessage,
		"expense_qr_message": d.ExpenseQrMessage, "domestic_totals": d.DomesticTotals,
		"webinvoice_history": d.WebinvoiceHistory, "pdf_name_with_slug": d.PdfNameWithSlug,
	})
	return row, err
}

type AppearanceForm struct {
	Theme             validation.Sometimes[models.Theme]             `json:"theme"`
	ThemeColor        validation.Sometimes[string]                   `json:"theme_color" transform:"lowercase"`
	ShowQr            validation.Sometimes[bool]                     `json:"show_qr"`
	HeaderCover       validation.Sometimes[models.HeaderCover]       `json:"header_cover"`
	CondensedLines    validation.Sometimes[bool]                     `json:"condensed_lines"`
	SupplierTitle     validation.Sometimes[models.SupplierTitle]     `json:"supplier_title"`
	InvoiceQrMessage  validation.Sometimes[models.QrMessage]         `json:"invoice_qr_message"`
	ExpenseQrMessage  validation.Sometimes[models.QrMessage]         `json:"expense_qr_message"`
	DomesticTotals    validation.Sometimes[bool]                     `json:"domestic_totals"`
	WebinvoiceHistory validation.Sometimes[models.WebinvoiceHistory] `json:"webinvoice_history"`
	PdfNameWithSlug   validation.Sometimes[bool]                     `json:"pdf_name_with_slug"`
}

func (f *AppearanceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Theme, rule.Required, rule.In(models.Themes...)),
		rule.Field(&f.ThemeColor, rule.Required, rule.Regex(`^#[0-9a-fA-F]{6}$`)),
		rule.Field(&f.HeaderCover, rule.Required, rule.In(models.HeaderCovers...)),
		rule.Field(&f.SupplierTitle, rule.Required, rule.In(models.SupplierTitles...)),
		rule.Field(&f.InvoiceQrMessage, rule.Required, rule.In(models.InvoiceQrMessages...)),
		rule.Field(&f.ExpenseQrMessage, rule.Required, rule.In(models.ExpenseQrMessages...)),
		rule.Field(&f.WebinvoiceHistory, rule.Required, rule.In(models.WebinvoiceHistories...)),
	)
}

func (f AppearanceForm) values() db.Values {
	return db.Values{
		"theme": f.Theme, "theme_color": f.ThemeColor, "show_qr": f.ShowQr, "header_cover": f.HeaderCover,
		"condensed_lines": f.CondensedLines, "supplier_title": f.SupplierTitle,
		"invoice_qr_message": f.InvoiceQrMessage, "expense_qr_message": f.ExpenseQrMessage,
		"domestic_totals": f.DomesticTotals, "webinvoice_history": f.WebinvoiceHistory,
		"pdf_name_with_slug": f.PdfNameWithSlug,
	}
}

func SaveAppearance(ctx context.Context, accountID int64, f AppearanceForm) error {
	a, err := AppearanceOf(ctx, accountID)
	if err != nil {
		return err
	}
	return model.Update(ctx, &a, f.values())
}

func IssuedLookOf(ctx context.Context, i models.Invoice) (models.Appearance, error) {
	look, err := AppearanceOf(ctx, i.AccountID)
	return invoiceRenderLook(i, look), err
}

func invoiceRenderLook(i models.Invoice, look models.Appearance) models.Appearance {
	if i.Appearance == nil {
		return look
	}
	look.LogoFileID, look.SignatureFileID = i.LogoFileID, i.SignatureFileID
	return look.WithLook(i.Appearance.V)
}

type AppearanceImages struct {
	Logo      *models.FileRef `json:"logo"`
	Signature *models.FileRef `json:"signature"`
}

func AppearanceImagesOf(ctx context.Context, a models.Appearance) (AppearanceImages, error) {
	var images AppearanceImages
	for _, image := range []struct {
		id  *int64
		ref **models.FileRef
	}{{a.LogoFileID, &images.Logo}, {a.SignatureFileID, &images.Signature}} {
		if image.id == nil {
			continue
		}
		f, err := Find[models.File](ctx, a.AccountID, *image.id)
		if err != nil {
			return images, err
		}
		ref := f.Ref()
		*image.ref = &ref
	}
	return images, nil
}

func AccountSlugOf(ctx context.Context, accountID int64) (string, error) {
	account, err := model.Find[models.Account](ctx, accountID)
	if err != nil {
		return "", err
	}
	return documents.Slug(account.Name), nil
}

func SetAppearanceLogo(ctx context.Context, accountID int64, upload *web.Upload) error {
	return replaceAppearanceImage(ctx, accountID, "logo_file_id", upload)
}

func SetAppearanceSignature(ctx context.Context, accountID int64, upload *web.Upload) error {
	return replaceAppearanceImage(ctx, accountID, "signature_file_id", upload)
}

func RemoveAppearanceLogo(ctx context.Context, accountID int64) error {
	return replaceAppearanceImage(ctx, accountID, "logo_file_id", nil)
}

func RemoveAppearanceSignature(ctx context.Context, accountID int64) error {
	return replaceAppearanceImage(ctx, accountID, "signature_file_id", nil)
}

func replaceAppearanceImage(ctx context.Context, accountID int64, column string, upload *web.Upload) error {
	save := func(ctx context.Context, path string) error {
		if _, err := AppearanceOf(ctx, accountID); err != nil {
			return err
		}
		ids, err := db.Table("appearances").WhereEq("account_id", accountID).LockForUpdate().Pluck[*int64](ctx, column)
		if err != nil {
			return err
		}
		var next *int64
		if upload != nil {
			f, err := storeFile(ctx, accountID, upload, path, nil)
			if err != nil {
				return err
			}
			next = &f.ID
		}
		if _, err := model.Query[models.Appearance]().WhereEq("account_id", accountID).Update(ctx, db.Values{column: next}); err != nil {
			return err
		}
		if len(ids) == 0 || ids[0] == nil {
			return nil
		}
		if used, err := heldElsewhere(ctx, *ids[0]); err != nil || used {
			return err
		}
		old, err := Find[models.File](ctx, accountID, *ids[0])
		if err != nil {
			return err
		}
		return deleteFiles(ctx, []models.File{old})
	}
	if upload == nil {
		return db.Transaction(ctx, func(ctx context.Context) error { return save(ctx, "") })
	}
	return withUpload(ctx, accountID, upload.Extension(), save)
}
