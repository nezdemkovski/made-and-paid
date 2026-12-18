package movements

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/support/apierr"
	"app/support/toast"
)

type CandidateSearch struct {
	Q string `json:"q,omitempty"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.MovementForm]()
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := actions.FromRoute[models.BankAccount](r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.StoreMovement(r, models.CurrentAccountID(r), ledger.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "MOVEMENT_CREATED")
	return web.RedirectRoute("ledger-accounts.show", &ledger)
}

func Show(r *web.Request) *web.Response {
	search, err := r.Query[CandidateSearch]()
	if err != nil {
		return web.Fail(err)
	}
	movement, err := actions.FromRoute[models.BankMovement](r, "movement")
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	return inertia.Render("Bank/Movements/Show", inertia.Props{
		"movement": inertia.Lazy(func(ctx context.Context) (actions.Movement, error) {
			return actions.MovementOf(ctx, accountID, movement.ID)
		}).Live(events.AccountChanged{AccountID: accountID}),
		"candidates": inertia.Optional(apierr.Lookup(func(ctx context.Context) ([]actions.PairingCandidate, error) {
			return actions.PairingCandidates(ctx, accountID, movement.ID, search.Q)
		})),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.MovementForm]()
	if err != nil {
		return web.Fail(err)
	}
	movement, err := actions.FromRoute[models.BankMovement](r, "movement")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateMovement(r, models.CurrentAccountID(r), movement.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "MOVEMENT_SAVED")
	return web.RedirectRoute("movements.show", "movement", movement.ID)
}

func Destroy(r *web.Request) *web.Response {
	m, err := actions.FromRoute[models.BankMovement](r, "movement")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteMovement(r, models.CurrentAccountID(r), m.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "MOVEMENT_DELETED")
	return web.RedirectRoute("ledger-accounts.show", "bank_account", m.BankAccountID)
}
