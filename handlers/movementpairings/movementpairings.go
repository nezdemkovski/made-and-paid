package movementpairings

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.PairingForm]()
	if err != nil {
		return web.Fail(err)
	}
	movement, err := actions.FromRoute[models.BankMovement](r, "movement")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.PairMovement(r, models.CurrentAccountID(r), movement.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "MOVEMENT_PAIRED")
	return web.RedirectRoute("movements.show", "movement", movement.ID)
}
