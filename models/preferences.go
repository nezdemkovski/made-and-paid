package models

import (
	"time"

	"go.laravel.com/model"

	"app/lang"
)

type MenuItem string

const (
	MenuItemInvoices  MenuItem = "invoices"
	MenuItemExpenses  MenuItem = "expenses"
	MenuItemDeals     MenuItem = "deals"
	MenuItemInventory MenuItem = "inventory"
	MenuItemSubjects  MenuItem = "subjects"
	MenuItemReports   MenuItem = "reports"
)

var MenuItems = []MenuItem{MenuItemInvoices, MenuItemExpenses, MenuItemDeals, MenuItemInventory, MenuItemSubjects, MenuItemReports}

type InterfaceLanguage string

const (
	InterfaceCzech          InterfaceLanguage = "cs"
	InterfaceEnglish        InterfaceLanguage = "en"
	InterfaceGerman         InterfaceLanguage = "de-DE"
	InterfaceAustrianGerman InterfaceLanguage = "de-AT"
)

var InterfaceLanguages = interfaceLanguages()

func interfaceLanguages() []InterfaceLanguage {
	var out []InterfaceLanguage
	for _, tag := range lang.Interface() {
		out = append(out, InterfaceLanguage(tag))
	}
	return out
}

type AppTheme string

const (
	AppThemeLight AppTheme = "light"
	AppThemeDark  AppTheme = "dark"
	AppThemeAuto  AppTheme = "auto"
)

var AppThemes = []AppTheme{AppThemeLight, AppThemeDark, AppThemeAuto}

type Preferences struct {
	model.Model

	InterfaceLanguage  *InterfaceLanguage `json:"interface_language"`
	Language           Language           `json:"language"`
	ID                 int64              `json:"-"`
	UserID             int64              `json:"-"`
	AppTheme           AppTheme           `json:"app_theme"`
	MonthlySummary     bool               `json:"monthly_summary"`
	LastMonthlySummary *string            `json:"-"`
	CreatedAt          time.Time          `json:"-"`
	UpdatedAt          time.Time          `json:"-"`
}

func (Preferences) TableName() string { return "user_preferences" }
