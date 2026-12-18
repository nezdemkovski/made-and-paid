package acceptedinvitations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type InvitationToken struct {
	Token string `json:"token"`
}

func (f *InvitationToken) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required))
}

type invitationQuery struct {
	Token string `json:"token"`
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[invitationQuery]()
	if err != nil {
		return web.Fail(err)
	}
	invitation, err := actions.InvitationOf(r, q.Token)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AcceptedInvitations/Create", inertia.Props{
		"invitation": invitation, "token": q.Token, "emailMatches": invitation.Email == models.CurrentUser(r).Email,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[InvitationToken]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	accepted, err := actions.AcceptInvitation(r, form.Token, user.ID, user.Email)
	if err != nil {
		return web.Fail(err)
	}
	if !accepted {
		return web.Fail(actions.ErrInvitationNotFound)
	}
	toast.Flash(r, "INVITATION_ACCEPTED")
	return web.RedirectRoute("accounts.index")
}
