package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type AccountChanged struct {
	AccountID int64 `json:"account_id"`
}

func (e AccountChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("accounts.%d", e.AccountID))}
}
