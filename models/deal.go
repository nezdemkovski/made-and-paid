package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type DealStatus string

const (
	DealOpen DealStatus = "open"
	DealWon  DealStatus = "won"
	DealLost DealStatus = "lost"
)

var DealStatuses = []DealStatus{DealOpen, DealWon, DealLost}

var DealOutcomes = []DealStatus{DealWon, DealLost}

type DealEventKind string

const (
	DealStageChanged DealEventKind = "stage_changed"
	DealStepDone     DealEventKind = "step_done"
	DealEventWon     DealEventKind = "won"
	DealEventLost    DealEventKind = "lost"
	DealReopened     DealEventKind = "reopened"
)

type DealHistoryType string

const (
	DealHistoryNote  DealHistoryType = "note"
	DealHistoryEvent DealHistoryType = "event"
)

type DealFlow struct {
	model.Model

	ID        int64     `json:"id"`
	AccountID int64     `json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`

	Account    *Account    `json:"-" model:"belongs_to"`
	Stages     []DealStage `json:"stages,omitzero" model:"has_many"`
	Deals      []Deal      `json:"-" model:"has_many"`
	DealsCount *int        `json:"deal_count,omitzero" model:"count"`
}

type DealStage struct {
	model.Model

	ID         int64     `json:"id"`
	DealFlowID int64     `json:"deal_flow_id"`
	Name       string    `json:"name"`
	Position   int       `json:"position"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`

	DealFlow *DealFlow `json:"-" model:"belongs_to"`
	Deals    []Deal    `json:"-" model:"has_many"`
	HasDeals *bool     `json:"in_use,omitzero" model:"exists=deals"`
}

type Deal struct {
	model.Model

	ID           int64            `json:"id"`
	AccountID    int64            `json:"-"`
	ContactID    int64            `json:"contact_id"`
	DealFlowID   int64            `json:"deal_flow_id"`
	DealStageID  int64            `json:"deal_stage_id"`
	OwnerID      *int64           `json:"owner_id"`
	Name         string           `json:"name"`
	Amount       *numeric.Decimal `json:"amount"`
	Currency     string           `json:"currency"`
	ExchangeRate numeric.Decimal  `json:"exchange_rate"`
	AmountLocal  *numeric.Decimal `json:"amount_local"`
	StartDate    date.Date        `json:"start_date"`
	Status       DealStatus       `json:"status"`
	ClosedOn     *date.Date       `json:"closed_on"`
	CreatedAt    time.Time        `json:"created_at"`
	UpdatedAt    time.Time        `json:"-"`

	Account   *Account       `json:"-" model:"belongs_to"`
	Contact   *Contact       `json:"-" model:"belongs_to"`
	DealStage *DealStage     `json:"-" model:"belongs_to"`
	Owner     *User          `json:"-" model:"belongs_to"`
	NextSteps []DealNextStep `json:"-" model:"has_many"`
	NextStep  *DealNextStep  `json:"-" model:"has_one,of_many=min:due_on,scope=Open"`
}

func (d Deal) IsOpen() bool { return d.Status == DealOpen }

type DealNextStep struct {
	model.Model

	ID          int64      `json:"id"`
	DealID      int64      `json:"deal_id"`
	AssigneeID  *int64     `json:"assignee_id"`
	Name        string     `json:"name"`
	DueOn       date.Date  `json:"due_on"`
	CompletedOn *date.Date `json:"completed_on"`
	CreatedAt   time.Time  `json:"-"`
	UpdatedAt   time.Time  `json:"-"`

	Assignee *User `json:"-" model:"belongs_to"`
}

func (DealNextStep) Open(q *model.Builder[DealNextStep]) *model.Builder[DealNextStep] {
	return q.WhereNull("completed_on")
}

type DealNote struct {
	model.Model

	ID        int64     `json:"id"`
	DealID    int64     `json:"deal_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}

type DealEvent struct {
	model.Model

	ID        int64         `json:"id"`
	DealID    int64         `json:"deal_id"`
	Kind      DealEventKind `json:"kind"`
	Detail    *string       `json:"detail"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"-"`
}
