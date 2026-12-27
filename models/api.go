package models

import (
	"time"

	"go.laravel.com/model"
)

type APICredential struct {
	model.Model

	ID         int64      `json:"id"`
	UserID     int64      `json:"-"`
	Name       string     `json:"name"`
	ClientID   string     `json:"client_id"`
	SecretHash string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"-"`
}

func (APICredential) TableName() string { return "api_credentials" }
