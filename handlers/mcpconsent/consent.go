package mcpconsent

import (
	"context"
	"crypto/rand"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/mcpoauth"
	"app/models"
)

const pendingKey = "mcp_direct_write_consent"

type access struct {
	ID       int64
	Role     models.Role
	Sections []models.Section
}

type pending struct {
	Memberships map[int64]access
	Nonce       string
	UserID      int64
	Query       string
	ExpiresAt   time.Time
}

type Consent struct{ Server *mcpoauth.Server }

func (c Consent) Show(r *web.Request) *web.Response {
	if len(r.URL.RawQuery) > 4096 {
		return web.Abort(400)
	}
	consent, err := c.Server.Check(r, r.URL.RawQuery)
	if err != nil {
		return web.Abort(400)
	}
	user := models.CurrentUser(r)
	companies, err := actions.UserAccountsOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	companies = slices.DeleteFunc(companies, func(company actions.UserAccount) bool { return company.MCPDisabled })
	nonce := inertia.Lazy(func(ctx context.Context) (string, error) {
		memberships := make(map[int64]access, len(companies))
		for _, company := range companies {
			memberships[company.ID] = access{ID: company.MembershipID, Role: company.Role, Sections: company.Sections}
		}
		item := pending{Memberships: memberships, Nonce: rand.Text(), UserID: user.ID, Query: r.URL.RawQuery, ExpiresAt: date.Now(r).Add(10 * time.Minute)}
		r.Session().Put(pendingKey, item)
		return item.Nonce, nil
	})
	offline := slices.Contains(consent.Scopes, mcpoauth.Offline)
	scopes := slices.DeleteFunc(consent.Scopes, func(s string) bool { return s == mcpoauth.Offline })
	return inertia.Render("Auth/MCPConsent", inertia.Props{
		"nonce": nonce, "companies": companies, "offline": offline,
		"scopes":     scopes,
		"unverified": consent.Unverified, "clientId": consent.ClientID, "clientName": consent.ClientName, "callback": consent.Callback, "email": user.Email,
	}).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer").WithHeader("X-Frame-Options", "DENY")
}

func (c Consent) Store(r *web.Request) *web.Response {
	input, err := r.Validate[actions.MCPConsentForm]()
	if err != nil {
		return web.Fail(err)
	}
	item, ok := r.Session().Value[pending](pendingKey)
	uid := models.CurrentUser(r).ID
	if !ok || item.UserID != uid || input.Nonce != item.Nonce || !item.ExpiresAt.After(date.Now(r)) {
		return web.Abort(403)
	}
	r.Session().Forget(pendingKey)
	var choices []mcpoauth.CompanyChoice
	if input.Approve {
		for _, company := range input.Companies {
			expected, ok := item.Memberships[company.AccountID]
			if !ok {
				return web.Abort(403)
			}
			delete(item.Memberships, company.AccountID)
			m, ok, err := models.MembershipOf(r, uid, company.AccountID)
			if err != nil {
				return web.Fail(err)
			}
			if !ok || expected.ID != m.ID || expected.Role != m.Role || !slices.Equal(expected.Sections, models.ViewableSections(models.WithMembership(r, m))) {
				return web.Abort(403)
			}
			choices = append(choices, mcpoauth.CompanyChoice{Membership: m, Scopes: company.Scopes})
		}
	}
	target, err := c.Server.Decide(r, item.Query, uid, choices)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Location(target).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}
