package actions

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/support/apierr"
)

var (
	ErrInvitationNotFound = apierr.NotFound("INVITATION_NOT_FOUND", "Invitation not found")
	ErrMemberNotFound     = apierr.NotFound("MEMBER_NOT_FOUND", "Member not found")
	errSectionRequired    = apierr.BadRequest("MEMBER_SECTION_REQUIRED", "A member needs the invoices or the expenses section").On("sections")
	errReportsSections    = apierr.BadRequest("MEMBER_REPORTS_SECTIONS", "The reports section needs both invoices and expenses").On("sections")
)

var MemberSections = []models.Section{models.SectionInvoices, models.SectionExpenses, models.SectionReports}

type MemberView struct {
	ID               int64            `json:"id"`
	UserID           *int64           `json:"user_id"`
	Email            string           `json:"email"`
	Name             *string          `json:"name"`
	Role             models.Role      `json:"role"`
	Sections         []models.Section `json:"sections"`
	Pending          bool             `json:"pending"`
	TwoFactorEnabled bool             `json:"two_factor_enabled"`
	InvitedAt        time.Time        `json:"invited_at"`
	AcceptedAt       *time.Time       `json:"accepted_at"`
}

type memberRow struct {
	models.Membership
	Name                 *string    `db:"name"`
	TwoFactorConfirmedAt *time.Time `db:"two_factor_confirmed_at"`
}

func MembersOf(ctx context.Context, accountID int64) ([]MemberView, error) {
	rows, err := db.Table("memberships").LeftJoin("users", "users.id", "=", "memberships.user_id").
		Select("memberships.*").SelectRaw("users.name as name, users.two_factor_confirmed_at as two_factor_confirmed_at").
		WhereEq("memberships.account_id", accountID).
		OrderByRaw("memberships.role = ? desc", models.RoleOwner).OrderBy("memberships.id").Get[memberRow](ctx)
	if err != nil {
		return nil, err
	}
	out := make([]MemberView, 0, len(rows))
	for _, m := range rows {
		out = append(out, MemberView{
			ID: m.ID, UserID: m.UserID, Email: m.Email, Name: m.Name, Role: m.Role, Sections: m.Sections.V,
			Pending: m.AcceptedAt == nil, TwoFactorEnabled: m.TwoFactorConfirmedAt != nil,
			InvitedAt: m.InvitedAt, AcceptedAt: m.AcceptedAt,
		})
	}
	return out, nil
}

func MemberSectionsFor(role models.Role, sections []models.Section) ([]models.Section, error) {
	if role != models.RoleWrite && role != models.RoleRead {
		return []models.Section{}, nil
	}
	if sections == nil {
		return models.DefaultSections, nil
	}
	invoices := slices.Contains(sections, models.SectionInvoices)
	expenses := slices.Contains(sections, models.SectionExpenses)
	if !invoices && !expenses {
		return nil, errSectionRequired
	}
	if slices.Contains(sections, models.SectionReports) && !(invoices && expenses) {
		return nil, errReportsSections
	}
	out := []models.Section{}
	for _, s := range MemberSections {
		if slices.Contains(sections, s) {
			out = append(out, s)
		}
	}
	return out, nil
}

type InvitationView struct {
	Email       string `json:"email"`
	AccountName string `json:"account_name"`
	HasLogin    bool   `json:"has_login"`
}

func InvitationOf(ctx context.Context, token string) (InvitationView, error) {
	m, err := model.Query[models.Membership]().With("account").
		WhereEq("invite_token_hash", HashToken(token)).WhereNull("user_id").First(ctx)
	if db.IsNotFound(err) {
		return InvitationView{}, ErrInvitationNotFound
	}
	if err != nil {
		return InvitationView{}, err
	}
	hasLogin, err := model.Query[models.User]().WhereEq("email", m.Email).Exists(ctx)
	if err != nil {
		return InvitationView{}, err
	}
	return InvitationView{Email: m.Email, AccountName: m.Account.Name, HasLogin: hasLogin}, nil
}

type MemberInvitation struct {
	MembershipID int64
	Token        string
	URL          string
	EmailError   error
}

func memberEmailTaken() error {
	return &web.InputError{Fields: validation.Errors{{Field: "email", Messages: []string{"This email is already in the account."}}}}
}

func UpdateMembershipEmails(ctx context.Context, userID int64, email string) error {
	_, err := model.Query[models.Membership]().WhereEq("user_id", userID).Update(ctx, db.Values{"email": email})
	if db.IsUniqueViolation(err) {
		return memberEmailTaken()
	}
	return err
}

func InviteMember(ctx context.Context, accountID int64, email string, role models.Role, sections []models.Section) (MemberInvitation, error) {
	taken, err := model.Query[models.Membership]().WhereEq("account_id", accountID).WhereEq("email", email).Exists(ctx)
	if err != nil {
		return MemberInvitation{}, err
	}
	if taken {
		return MemberInvitation{}, memberEmailTaken()
	}
	granted, err := MemberSectionsFor(role, sections)
	if err != nil {
		return MemberInvitation{}, err
	}
	token, hashed := NewInvitationToken()
	m := models.Membership{
		AccountID: accountID, Email: email, Role: role, Sections: db.NewJSON(granted), InviteTokenHash: &hashed, InvitedAt: date.Now(ctx),
	}
	if err := model.Create(ctx, &m); err != nil {
		if db.IsUniqueViolation(err) {
			return MemberInvitation{}, memberEmailTaken()
		}
		return MemberInvitation{}, err
	}
	url, err := urls.Route(ctx, "invitations.show", "token", token)
	if err != nil {
		return MemberInvitation{}, err
	}
	return MemberInvitation{MembershipID: m.ID, Token: token, URL: url, EmailError: SendInvitationEmail(ctx, accountID, email, token)}, nil
}
