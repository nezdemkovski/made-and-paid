package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Account struct {
	model.Model

	MCPDisabled bool      `json:"-"`
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Role string

const (
	RoleOwner      Role = "owner"
	RoleWrite      Role = "write"
	RoleRead       Role = "read"
	RoleAccountant Role = "accountant"
)

var GrantableRoles = []Role{RoleWrite, RoleRead, RoleAccountant}

type Section string

const (
	SectionInvoices Section = "invoices"
	SectionExpenses Section = "expenses"
	SectionReports  Section = "reports"
	SectionContacts Section = "contacts"
	SectionSettings Section = "settings"
)

var DefaultSections = []Section{SectionInvoices, SectionExpenses, SectionReports}

var restrictedSections = []Section{SectionInvoices, SectionExpenses, SectionReports}

type Membership struct {
	model.Model

	ID              int64              `json:"id"`
	AccountID       int64              `json:"account_id"`
	UserID          *int64             `json:"user_id"`
	Email           string             `json:"email"`
	Role            Role               `json:"role"`
	Sections        db.JSON[[]Section] `json:"sections"`
	InviteTokenHash *string            `json:"-"`
	IsDefault       bool               `json:"is_default"`
	InvitedAt       time.Time          `json:"invited_at"`
	AcceptedAt      *time.Time         `json:"accepted_at"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`

	Account *Account `json:"account,omitzero" model:"belongs_to"`
}

func (m Membership) Grants(s Section) bool {
	return slices.Contains(m.Sections.V, s)
}

type membershipKey struct{}

func WithMembership(ctx context.Context, m Membership) context.Context {
	return context.WithValue(ctx, membershipKey{}, m)
}

func CurrentMembership(ctx context.Context) (Membership, bool) {
	m, ok := ctx.Value(membershipKey{}).(Membership)
	return m, ok
}

func CurrentAccountID(ctx context.Context) int64 {
	m, _ := CurrentMembership(ctx)
	return m.AccountID
}

func InAccount[T any](accountID int64) func(*model.Builder[T]) *model.Builder[T] {
	return func(q *model.Builder[T]) *model.Builder[T] { return q.WhereEq("account_id", accountID) }
}

type locationKey struct{}

func WithAccountLocation(ctx context.Context, loc *time.Location) context.Context {
	return context.WithValue(ctx, locationKey{}, loc)
}

func AccountLocation(ctx context.Context) *time.Location {
	if loc, ok := ctx.Value(locationKey{}).(*time.Location); ok {
		return loc
	}
	return time.UTC
}

const (
	MinYear = 1990
	MaxYear = 2100
)

func Today(ctx context.Context) date.Date {
	return date.TodayIn(ctx, AccountLocation(ctx))
}

func (m Membership) CanView(s Section) bool {
	return m.Role == RoleOwner || m.Role == RoleAccountant || !slices.Contains(restrictedSections, s) || m.Grants(s)
}

func ViewSection(s Section) auth.Ability[User] {
	return func(ctx context.Context, _ *User) error {
		m, ok := CurrentMembership(ctx)
		if !ok {
			return auth.Deny("No account.")
		}
		return auth.Allow(m.CanView(s))
	}
}

func ChangeSection(s Section) auth.Ability[User] {
	return func(ctx context.Context, _ *User) error {
		m, ok := CurrentMembership(ctx)
		switch {
		case !ok:
			return auth.Deny("No account.")
		case m.Role == RoleOwner:
			return nil
		case m.Role != RoleWrite:
			return auth.Deny("This account lets you only read.")
		}
		return auth.Allow(!slices.Contains(restrictedSections, s) || m.Grants(s))
	}
}

func ChangeSectionAsAccountant(s Section) auth.Ability[User] {
	return func(ctx context.Context, u *User) error {
		if m, ok := CurrentMembership(ctx); ok && m.Role == RoleAccountant {
			return nil
		}
		return ChangeSection(s)(ctx, u)
	}
}

func OwnAccount() auth.Ability[User] {
	return func(ctx context.Context, _ *User) error {
		m, ok := CurrentMembership(ctx)
		return auth.Allow(ok && m.Role == RoleOwner)
	}
}

func Can(ctx context.Context, ability auth.Ability[User]) bool {

	allowed, _ := auth.Can(ctx, ability)
	return allowed
}

var AllSections = []Section{SectionInvoices, SectionExpenses, SectionReports, SectionContacts, SectionSettings}

func ViewableSections(ctx context.Context) []Section {
	out := []Section{}
	for _, s := range AllSections {
		if Can(ctx, ViewSection(s)) {
			out = append(out, s)
		}
	}
	return out
}

var menuItemSections = map[MenuItem]Section{
	MenuItemInvoices:  SectionInvoices,
	MenuItemExpenses:  SectionExpenses,
	MenuItemDeals:     SectionContacts,
	MenuItemInventory: SectionInvoices,
	MenuItemSubjects:  SectionContacts,
	MenuItemReports:   SectionReports,
}

type Access struct {
	Owner            bool             `json:"owner"`
	MenuItems        []MenuItem       `json:"menu_items"`
	Panels           []DashboardPanel `json:"panels"`
	WritableSections []Section        `json:"writable_sections"`
	ManageMembers    bool             `json:"manage_members"`
}

func VisiblePanels(ctx context.Context, panels []DashboardPanel) []DashboardPanel {
	out := []DashboardPanel{}
	for _, p := range panels {
		permission := ViewSection
		if p == PanelQuickLinks || p == PanelDrafts {
			permission = ChangeSection
		}
		sections, ok := panelSections[p]
		if !ok || slices.ContainsFunc(sections, func(s Section) bool { return Can(ctx, permission(s)) }) {
			out = append(out, p)
		}
	}
	return out
}

func CurrentAccess(ctx context.Context, panels []DashboardPanel) *Access {
	if _, ok := CurrentMembership(ctx); !ok {
		return nil
	}
	access := &Access{
		Owner:            Can(ctx, OwnAccount()),
		MenuItems:        []MenuItem{},
		Panels:           panels,
		WritableSections: []Section{},
		ManageMembers:    Can(ctx, OwnAccount()),
	}
	for _, item := range MenuItems {
		if Can(ctx, ViewSection(menuItemSections[item])) {
			access.MenuItems = append(access.MenuItems, item)
		}
	}
	for _, s := range AllSections {
		if Can(ctx, ChangeSection(s)) {
			access.WritableSections = append(access.WritableSections, s)
		}
	}
	return access
}

const (
	AccountCookie         = "account"
	AccountCookieLifetime = 400 * 24 * time.Hour
)

func AcceptedMemberships(userID int64) func(*model.Builder[Membership]) *model.Builder[Membership] {
	return func(q *model.Builder[Membership]) *model.Builder[Membership] {
		return q.WhereEq("user_id", userID).WhereNotNull("accepted_at")
	}
}

func MembershipOf(ctx context.Context, userID, accountID int64) (Membership, bool, error) {
	memberships, err := model.Query[Membership]().Scope(AcceptedMemberships(userID)).WhereEq("account_id", accountID).Limit(1).Get(ctx)
	if err != nil || len(memberships) == 0 {
		return Membership{}, false, err
	}
	return memberships[0], true, nil
}

func DefaultMembershipOf(ctx context.Context, userID int64) (Membership, bool, error) {
	memberships, err := model.Query[Membership]().Scope(AcceptedMemberships(userID)).OrderByDesc("is_default").OrderBy("id").Limit(1).Get(ctx)
	if err != nil || len(memberships) == 0 {
		return Membership{}, false, err
	}
	return memberships[0], true, nil
}
