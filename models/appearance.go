package models

import (
	"time"

	"go.laravel.com/model"
)

type Theme string

const (
	ThemeLedger    Theme = "ledger"
	ThemeStudio    Theme = "studio"
	ThemeBrief     Theme = "brief"
	ThemeMaison    Theme = "maison"
	ThemeAtlas     Theme = "atlas"
	ThemeNoir      Theme = "noir"
	ThemeFolio     Theme = "folio"
	ThemeFlare     Theme = "flare"
	ThemeFrame     Theme = "frame"
	ThemeFineprint Theme = "fineprint"
	ThemeFern      Theme = "fern"
	ThemeFlux      Theme = "flux"
)

type ThemeDesign struct {
	Value          Theme  `json:"value"`
	Name           string `json:"name"`
	Color          string `json:"color"`
	Cover          bool   `json:"cover"`
	FooterSupplier bool   `json:"footerSupplier"`
}

var ThemeDesigns = []ThemeDesign{
	{Value: ThemeLedger, Name: "Ledger", Color: "#ff5625"},
	{Value: ThemeStudio, Name: "Studio", Color: "#3929d6", Cover: true},
	{Value: ThemeBrief, Name: "Brief", Color: "#ffd044"},
	{Value: ThemeMaison, Name: "Maison", Color: "#832f42"},
	{Value: ThemeAtlas, Name: "Atlas", Color: "#106861"},
	{Value: ThemeNoir, Name: "Noir", Color: "#c3c6cd"},
	{Value: ThemeFolio, Name: "Folio", Color: "#333333"},
	{Value: ThemeFlare, Name: "Flare", Color: "#9b1d4a", Cover: true},
	{Value: ThemeFineprint, Name: "Fineprint", Color: "#d9302c", FooterSupplier: true},
	{Value: ThemeFrame, Name: "Frame", Color: "#2f6fd6"},
	{Value: ThemeFern, Name: "Fern", Color: "#7a9a3a"},
	{Value: ThemeFlux, Name: "Flux", Color: "#f5c242", FooterSupplier: true},
}

var Themes = func() []Theme {
	values := make([]Theme, len(ThemeDesigns))
	for i, design := range ThemeDesigns {
		values[i] = design.Value
	}
	return values
}()

type HeaderCover string

const (
	HeaderCover1  HeaderCover = "cover-1"
	HeaderCover2  HeaderCover = "cover-2"
	HeaderCover3  HeaderCover = "cover-3"
	HeaderCover4  HeaderCover = "cover-4"
	HeaderCover5  HeaderCover = "cover-5"
	HeaderCover6  HeaderCover = "cover-6"
	HeaderCover7  HeaderCover = "cover-7"
	HeaderCover8  HeaderCover = "cover-8"
	HeaderCover9  HeaderCover = "cover-9"
	HeaderCover10 HeaderCover = "cover-10"
)

var HeaderCovers = []HeaderCover{HeaderCover1, HeaderCover2, HeaderCover3, HeaderCover4, HeaderCover5, HeaderCover6, HeaderCover7, HeaderCover8, HeaderCover9, HeaderCover10}

type SupplierTitle string

const (
	SupplierTitleThanks   SupplierTitle = "thanks"
	SupplierTitleThankYou SupplierTitle = "thank_you"
	SupplierTitleSupplier SupplierTitle = "supplier"
)

var SupplierTitles = []SupplierTitle{SupplierTitleThanks, SupplierTitleThankYou, SupplierTitleSupplier}

type QrMessage string

const (
	QrMessageQrPlatba     QrMessage = "qrplatba"
	QrMessageClientName   QrMessage = "client_name"
	QrMessageSupplierName QrMessage = "supplier_name"
	QrMessageAccountName  QrMessage = "account_name"
)

var (
	InvoiceQrMessages = []QrMessage{QrMessageQrPlatba, QrMessageClientName, QrMessageAccountName}
	ExpenseQrMessages = []QrMessage{QrMessageQrPlatba, QrMessageSupplierName, QrMessageAccountName}
)

type WebinvoiceHistory string

const (
	WebinvoiceHistoryNone   WebinvoiceHistory = "none"
	WebinvoiceHistoryLast5  WebinvoiceHistory = "last_5"
	WebinvoiceHistoryPortal WebinvoiceHistory = "portal"
)

var WebinvoiceHistories = []WebinvoiceHistory{WebinvoiceHistoryNone, WebinvoiceHistoryLast5, WebinvoiceHistoryPortal}

type Appearance struct {
	model.Model

	ID                int64             `json:"-"`
	AccountID         int64             `json:"-"`
	Theme             Theme             `json:"theme"`
	ThemeColor        string            `json:"theme_color"`
	ShowQr            bool              `json:"show_qr"`
	HeaderCover       HeaderCover       `json:"header_cover"`
	CondensedLines    bool              `json:"condensed_lines"`
	SupplierTitle     SupplierTitle     `json:"supplier_title"`
	InvoiceQrMessage  QrMessage         `json:"invoice_qr_message"`
	ExpenseQrMessage  QrMessage         `json:"expense_qr_message"`
	DomesticTotals    bool              `json:"domestic_totals"`
	WebinvoiceHistory WebinvoiceHistory `json:"webinvoice_history"`
	PdfNameWithSlug   bool              `json:"pdf_name_with_slug"`
	LogoFileID        *int64            `json:"-"`
	SignatureFileID   *int64            `json:"-"`
	CreatedAt         time.Time         `json:"-"`
	UpdatedAt         time.Time         `json:"-"`
}

type InvoiceLook struct {
	ShowQr           bool          `json:"show_qr"`
	InvoiceQrMessage QrMessage     `json:"invoice_qr_message"`
	DomesticTotals   bool          `json:"domestic_totals"`
	ThemeColor       string        `json:"theme_color"`
	HeaderCover      HeaderCover   `json:"header_cover"`
	CondensedLines   bool          `json:"condensed_lines"`
	SupplierTitle    SupplierTitle `json:"supplier_title"`
}

func DefaultAppearance(accountID int64) Appearance {
	return Appearance{
		AccountID: accountID, Theme: ThemeFolio, ThemeColor: "#333333", ShowQr: true,
		HeaderCover: HeaderCover1, SupplierTitle: SupplierTitleThanks,
		InvoiceQrMessage: QrMessageClientName, ExpenseQrMessage: QrMessageAccountName,
		DomesticTotals: true, WebinvoiceHistory: WebinvoiceHistoryLast5, PdfNameWithSlug: true,
	}
}

func (a Appearance) Look() InvoiceLook {
	return InvoiceLook{ShowQr: a.ShowQr, InvoiceQrMessage: a.InvoiceQrMessage, DomesticTotals: a.DomesticTotals, ThemeColor: a.ThemeColor, HeaderCover: a.HeaderCover, CondensedLines: a.CondensedLines, SupplierTitle: a.SupplierTitle}
}

func (a Appearance) WithLook(p InvoiceLook) Appearance {
	a.ShowQr, a.InvoiceQrMessage = p.ShowQr, p.InvoiceQrMessage
	a.DomesticTotals = p.DomesticTotals
	a.ThemeColor, a.HeaderCover, a.CondensedLines, a.SupplierTitle = p.ThemeColor, p.HeaderCover, p.CondensedLines, p.SupplierTitle
	return a
}
