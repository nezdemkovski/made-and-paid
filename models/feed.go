package models

import (
	"time"

	"go.laravel.com/model"
)

type FeedToken struct {
	model.Model

	ID           int64      `json:"-"`
	AccountID    int64      `json:"-"`
	MembershipID int64      `json:"-"`
	Token        string     `json:"-"`
	CreatedAt    time.Time  `json:"-"`
	UpdatedAt    *time.Time `json:"-"`
}

func (FeedToken) TableName() string { return "feed_tokens" }
