package dismissedmovements

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	movement, err := actions.FromRoute[models.BankMovement](r, "movement")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DismissMovement(r, models.CurrentAccountID(r), movement.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "MOVEMENT_DISMISSED")
	return web.RedirectRoute("movements.show", "movement", movement.ID)
}
