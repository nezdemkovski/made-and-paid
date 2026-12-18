package ownershiptransfers

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type TransferForm struct {
	Password string `json:"password"`
	Email    string `json:"email" transform:"lowercase"`
}

func (f *TransferForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

type transferLinks struct {
	OwnerURL    string `json:"owner_url"`
	NewOwnerURL string `json:"new_owner_url"`
}

func Create(r *web.Request) *web.Response {
	pending, err := actions.PendingTransferOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("OwnershipTransfers/Create", inertia.Props{"transfer": pending})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TransferForm]()
	if err != nil {
		return web.Fail(err)
	}

	req, err := actions.RequestTransfer(r, models.CurrentAccountID(r), *models.CurrentUser(r), form.Email)
	if req.Transfer.ID == 0 {
		return web.Fail(err)
	}
	if err != nil {
		r.Report(err)
		inertia.Flash(r, "ownershipTransferLinks", transferLinks{OwnerURL: req.OwnerURL, NewOwnerURL: req.NewURL})
	}
	inertia.Flash(r, "ownershipTransferEmailed", req.Emailed)
	toast.FlashWith(r, "OWNERSHIP_TRANSFER_REQUESTED", map[string]any{"email": form.Email})
	return web.RedirectRoute("ownership-transfers.create")
}

func Destroy(r *web.Request) *web.Response {
	transfer, err := actions.FromRoute[models.OwnershipTransfer](r, "transfer")
	if err != nil {
		return web.Fail(err)
	}
	if transfer.CompletedAt != nil {
		return web.Fail(actions.ErrTransferNotFound)
	}

	if err := actions.CancelTransfer(r, models.CurrentAccountID(r)); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "OWNERSHIP_TRANSFER_CANCELLED")
	return web.RedirectRoute("ownership-transfers.create")
}
