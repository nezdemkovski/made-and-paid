package models

import (
	"slices"
	"time"

	"github.com/invopop/gobl/currency"

	"go.laravel.com/model"

	"app/lang"
)

type PaymentMethod string

const (
	PaymentMethodBank   PaymentMethod = "bank"
	PaymentMethodCard   PaymentMethod = "card"
	PaymentMethodCash   PaymentMethod = "cash"
	PaymentMethodCOD    PaymentMethod = "cod"
	PaymentMethodCustom PaymentMethod = "custom"
)

var PaymentMethods = []PaymentMethod{PaymentMethodBank, PaymentMethodCard, PaymentMethodCash, PaymentMethodCOD, PaymentMethodCustom}

type Language string

const (
	LanguageCzech   Language = "cs"
	LanguageSlovak  Language = "sk"
	LanguageEnglish Language = "en"
	LanguageGerman  Language = "de"
)

var Languages = documentLanguages()

func documentLanguages() []Language {
	var out []Language
	for _, tag := range lang.Documents() {
		out = append(out, Language(tag))
	}
	return out
}

func (l Language) Tag() lang.Tag { return lang.Tag(l) }

type VatPriceMode string

const (
	VatPriceWithoutVat       VatPriceMode = "without_vat"
	VatPriceFromTotalWithVat VatPriceMode = "from_total_with_vat"
)

var VatPriceModes = []VatPriceMode{VatPriceWithoutVat, VatPriceFromTotalWithVat}

var Currencies = func() []string {
	codes := []string{"EUR", "USD", "GBP", "CHF"}
	priority := len(codes)
	for _, def := range currency.Definitions() {
		code := string(def.ISOCode)
		if len(code) == 3 && def.ISONumeric != "" && !slices.Contains(codes[:priority], code) {
			codes = append(codes, code)
		}
	}
	slices.Sort(codes[priority:])
	return codes
}()

type RegistryUpdateMode string

const (
	RegistryUpdatesDisabled RegistryUpdateMode = "disabled"
	RegistryUpdatesOn       RegistryUpdateMode = "on"
	RegistryUpdatesOff      RegistryUpdateMode = "off"
)

var RegistryUpdateModes = []RegistryUpdateMode{RegistryUpdatesDisabled, RegistryUpdatesOn, RegistryUpdatesOff}

type DocumentSettings struct {
	model.Model

	RegistryUpdates              RegistryUpdateMode `json:"registry_updates"`
	ID                           int64              `json:"-"`
	AccountID                    int64              `json:"-"`
	Due                          int                `json:"due"`
	PaymentMethod                PaymentMethod      `json:"payment_method"`
	CustomPaymentMethod          *string            `json:"custom_payment_method"`
	UnitName                     *string            `json:"unit_name"`
	Language                     Language           `json:"language"`
	Currency                     string             `json:"currency"`
	RoundTotal                   bool               `json:"round_total"`
	InvoiceNote                  *string            `json:"invoice_note"`
	FooterNote                   *string            `json:"footer_note"`
	DefaultVatRate               VatRate            `json:"default_vat_rate"`
	VatPriceMode                 VatPriceMode       `json:"vat_price_mode"`
	AutosetBankAccountByCurrency bool               `json:"autoset_bank_account_by_currency"`
	CreatedAt                    time.Time          `json:"-"`
	UpdatedAt                    time.Time          `json:"-"`
}

func (DocumentSettings) TableName() string { return "document_settings" }
