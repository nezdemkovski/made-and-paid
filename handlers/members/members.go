package members

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
	"app/support/toast"
)

type MemberInvitation struct {
	Email    string           `json:"email" transform:"lowercase"`
	Role     models.Role      `json:"role"`
	Sections []models.Section `json:"sections,omitempty"`
}

func (f *MemberInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Role, rule.Required, rule.In(models.GrantableRoles...)),
		rule.Field(&f.Sections, rule.Each(rule.In(actions.MemberSections...))),
	)
}

func Index(r *web.Request) *web.Response {
	members, err := actions.MembersOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	account, err := model.Find[models.Account](r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Members/Index", inertia.Props{"assistantAccess": !account.MCPDisabled, "companyName": account.Name, "companyId": account.ID, "members": members, "roles": models.GrantableRoles, "sections": actions.MemberSections})
}

type sentInvitation struct {
	Token   string `json:"token"`
	URL     string `json:"url"`
	Emailed bool   `json:"emailed"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MemberInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	invitation, err := actions.InviteMember(r, models.CurrentAccountID(r), form.Email, form.Role, form.Sections)
	if err != nil {
		return web.Fail(err)
	}
	if invitation.EmailError != nil {
		r.Report(invitation.EmailError)
	}
	inertia.Flash(r, "createdSettingId", invitation.MembershipID)
	inertia.Flash(r, "invitation", sentInvitation{Token: invitation.Token, URL: invitation.URL, Emailed: invitation.EmailError == nil})
	return web.RedirectRoute("members.index")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.MemberChange]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = changes.Apply[models.Membership](r, "member", func(ctx context.Context, accountID, id int64) error {
		return actions.ChangeMember(ctx, accountID, id, form)
	})
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "MEMBER_SAVED")
	return web.RedirectRoute("members.index")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := changes.Apply[models.Membership](r, "member", actions.RemoveMember); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "MEMBER_REMOVED")
	return web.RedirectRoute("members.index")
}
