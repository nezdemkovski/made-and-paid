package models

import (
	"time"

	"go.laravel.com/model"
)

var TagColors = []string{
	"#EE634C", "#ED912C", "#F1C40F", "#EBEB34", "#A4C152", "#7EDD6E", "#29B973", "#88F1F6",
	"#5AB9EA", "#3A56EC", "#AC72C3", "#EA8BD7", "#FF4987", "#B6BFC5", "#818A91", "#435C71",
}

type Tag struct {
	model.Model

	ID        int64     `json:"id"`
	AccountID int64     `json:"-"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

func (Tag) InDocumentOrder(q *model.Builder[Tag]) *model.Builder[Tag] {
	return q.OrderByRaw("position").OrderBy("id")
}

type TagRef struct {
	ID    int64  `json:"id" db:"id"`
	Name  string `json:"name" db:"name"`
	Color string `json:"color" db:"color"`
}

type TagUsage struct {
	TagRef
	InvoiceCount int `json:"invoice_count" db:"invoice_count"`
	ExpenseCount int `json:"expense_count" db:"expense_count"`
}

func (t Tag) Ref() TagRef {
	return TagRef{ID: t.ID, Name: t.Name, Color: t.Color}
}
