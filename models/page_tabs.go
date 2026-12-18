package models

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type DocumentDialog string

const (
	DialogPayment DocumentDialog = "payment"
	DialogEmail   DocumentDialog = "email"
)

var DocumentDialogs = []DocumentDialog{DialogPayment, DialogEmail}

type DocumentDialogQuery struct {
	Dialog    *DocumentDialog `json:"dialog,omitempty"`
	EmailKind *EmailKind      `json:"email_kind,omitempty"`
}

func (q *DocumentDialogQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Dialog, rule.In(DocumentDialogs...)),
		rule.Field(&q.EmailKind, rule.In(EmailKinds...)),
	)
}

type AppearanceTab string

const (
	AppearanceTabLook    AppearanceTab = "look"
	AppearanceTabOptions AppearanceTab = "options"
)

var AppearanceTabs = []AppearanceTab{AppearanceTabLook, AppearanceTabOptions}

type TaxTab string

const (
	TaxTabAdvances   TaxTab = "advances"
	TaxTabDeductions TaxTab = "deductions"
)

var TaxTabs = []TaxTab{TaxTabAdvances, TaxTabDeductions}

type GoalTab string

const (
	GoalTabInvoices GoalTab = "invoices"
	GoalTabExpenses GoalTab = "expenses"
	GoalTabProfits  GoalTab = "profits"
)

var GoalTabs = []GoalTab{GoalTabInvoices, GoalTabExpenses, GoalTabProfits}
