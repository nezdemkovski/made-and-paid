package accountaccess

import (
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/apierr"
	"app/support/tax/country"
)

func CurrentAccount(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}
	membership, ok, err := resolveMembership(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	expected := r.Header.Get("X-Account-ID")
	if expected != "" && (!ok || expected != strconv.FormatInt(membership.AccountID, 10)) &&
		(r.Method != http.MethodGet || r.Header.Get("X-Inertia-Partial-Component") != "") &&
		!r.RouteIs("current-account.update", "logout") {
		return AccountChanged(r)
	}
	if !ok {
		return next(r)
	}
	ctx, err := actions.EnterAccountAs(r.Context(), membership, user)
	if err != nil {
		return web.Fail(err)
	}
	return next(r.WithContext(ctx))
}

type PinnedAccount struct{}

func (PinnedAccount) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Header.Get("X-Account-ID") != strconv.FormatInt(models.CurrentAccountID(r), 10) {
		return AccountChanged(r)
	}
	return next(r)
}

var errAccountChanged = apierr.Conflict("ACCOUNT_CHANGED", "You switched accounts in another tab. Switch back there and try again.")

func AccountChanged(r *web.Request) *web.Response { return errAccountChanged.JSON(r) }

func resolveMembership(r *web.Request, userID int64) (models.Membership, bool, error) {
	if c, err := r.Cookie(models.AccountCookie); err == nil {
		if id, err := strconv.ParseInt(c.Value, 10, 64); err == nil {
			m, ok, err := models.MembershipOf(r, userID, id)
			if err != nil || ok {
				return m, ok, err
			}
		}
	}
	return models.DefaultMembershipOf(r, userID)
}

type Member struct{}

func (Member) Handle(r *web.Request, next web.Next) *web.Response {
	if _, ok := models.CurrentMembership(r); !ok {
		if r.Method == http.MethodGet && !r.ExpectsJSON() {
			return web.RedirectRoute("accounts.index")
		}
		return web.Fail(auth.Deny("No account."))
	}
	return next(r)
}

type Can struct {
	Section          models.Section
	AccountantWrites bool
	ReadOnly         bool
}

func (c Can) Handle(r *web.Request, next web.Next) *web.Response {
	ability := models.ChangeSection(c.Section)
	switch {
	case c.ReadOnly || r.Method == http.MethodGet || r.Method == http.MethodHead:
		ability = models.ViewSection(c.Section)
	case c.AccountantWrites:
		ability = models.ChangeSectionAsAccountant(c.Section)
	}
	if err := auth.Authorize(r, ability); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

type OwnerOnly struct{}

func (OwnerOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.OwnAccount()); err != nil {
		return web.Fail(err)
	}
	return next(r)
}

type Requires func(actions.CountryCapabilities) bool

var (
	EET               Requires = func(c actions.CountryCapabilities) bool { return c.Fiscalization == actions.FiscalizationEET }
	AccountingReports Requires = func(c actions.CountryCapabilities) bool { return len(c.AccountingReports) > 0 }
	VATFilings        Requires = func(c actions.CountryCapabilities) bool { return c.VATFilings }
	IncomeTax         Requires = func(c actions.CountryCapabilities) bool { return c.IncomeTax }
	VATThreshold      Requires = func(c actions.CountryCapabilities) bool { return c.VATThreshold }
)

func AccountingReport(report country.AccountingReport) Requires {
	return func(c actions.CountryCapabilities) bool { return c.SupportsReport(report) }
}

func (requires Requires) Handle(r *web.Request, next web.Next) *web.Response {
	if !requires(actions.CurrentCapabilities(r)) {
		return web.Fail(actions.ErrCountryUnsupported)
	}
	return next(r)
}
