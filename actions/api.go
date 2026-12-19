package actions

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/identity"
	"app/models"
	"app/support/apierr"
)

const APITokenLifetime = 2 * time.Hour

var errInvalidClient = apierr.New(http.StatusUnauthorized, "INVALID_CLIENT", "The client credentials are not valid")

type APICredentialForm struct {
	Name string `json:"name"`
}

func (f *APICredentialForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

type IssuedAPICredential struct {
	Name         string `json:"name"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

type AccessToken struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

const (
	APICredentialCreated identity.EventKind = "api_credential_created"
	APICredentialRevoked identity.EventKind = "api_credential_revoked"
)

func APICredentialsOf(ctx context.Context, userID int64) ([]models.APICredential, error) {
	return model.Query[models.APICredential]().WhereEq("user_id", userID).OrderBy("id").Get(ctx)
}

func CreateAPICredential(ctx context.Context, userID int64, form APICredentialForm) (IssuedAPICredential, error) {
	secret := rand.Text()
	credential := models.APICredential{UserID: userID, Name: form.Name, ClientID: newClientID(), SecretHash: HashToken(secret)}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &credential); err != nil {
			return err
		}
		return identity.Record(ctx, userID, APICredentialCreated, "")
	})
	if err != nil {
		return IssuedAPICredential{}, fmt.Errorf("create api credential: %w", err)
	}
	return IssuedAPICredential{Name: credential.Name, ClientID: credential.ClientID, ClientSecret: secret}, nil
}

func RevokeAPICredential(ctx context.Context, userID, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		deleted, err := model.Query[models.APICredential]().WhereEq("user_id", userID).WhereEq("id", id).Delete(ctx)
		if err != nil {
			return err
		}
		if deleted == 0 {
			return apierr.NotFound("API_CREDENTIAL_NOT_FOUND", "API credential not found")
		}
		return identity.Record(ctx, userID, APICredentialRevoked, "")
	})
}

func IssueAccessToken(ctx context.Context, clientID, clientSecret string) (AccessToken, error) {
	credential, err := model.Query[models.APICredential]().WhereEq("client_id", clientID).First(ctx)
	if db.IsNotFound(err) {
		return AccessToken{}, errInvalidClient
	}
	if err != nil {
		return AccessToken{}, err
	}
	if subtle.ConstantTimeCompare([]byte(credential.SecretHash), []byte(HashToken(clientSecret))) != 1 {
		return AccessToken{}, errInvalidClient
	}
	now := date.Now(ctx)
	token := rand.Text()
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.APIToken]().WhereEq("api_credential_id", credential.ID).WhereLe("expires_at", now).Delete(ctx); err != nil {
			return err
		}
		issued := models.APIToken{APICredentialID: credential.ID, TokenHash: HashToken(token), ExpiresAt: now.Add(APITokenLifetime), CreatedAt: now}
		if err := model.Create(ctx, &issued); err != nil {
			return err
		}
		err := model.Update(ctx, &credential, db.Values{"last_used_at": now})
		return err
	})
	if err != nil {
		return AccessToken{}, fmt.Errorf("issue access token: %w", err)
	}
	return AccessToken{AccessToken: token, TokenType: "Bearer", ExpiresIn: int(APITokenLifetime.Seconds())}, nil
}

func UserByAccessToken(ctx context.Context, token string) (*models.User, error) {
	if token == "" {
		return nil, nil
	}
	type holder struct {
		CredentialID int64 `db:"credential_id"`
		UserID       int64 `db:"user_id"`
	}
	now := date.Now(ctx)
	holders, err := db.Select[holder](ctx, `update api_credentials c set last_used_at = ?
		from api_tokens t where t.api_credential_id = c.id and t.token_hash = ? and t.expires_at > ?
		returning c.user_id, c.id as credential_id`, now, HashToken(token), now)
	if err != nil || len(holders) == 0 {
		return nil, err
	}
	user, err := model.Find[models.User](ctx, holders[0].UserID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	user.APICredentialID = holders[0].CredentialID
	return &user, err
}

func CountAPIRequest(ctx context.Context, accountID int64) error {
	_, err := db.Table("api_request_counts").UpsertSet(ctx,
		[]db.Values{{"account_id": accountID, "month": startOfMonth(models.Today(ctx)), "requests": 1}},
		[]string{"account_id", "month"},
		db.Values{"requests": db.Raw("api_request_counts.requests + 1")},
	)
	return err
}

type APIRequestCounts struct {
	ThisMonth int64 `json:"this_month"`
	LastMonth int64 `json:"last_month"`
}

func APIRequestCountsOf(ctx context.Context, accountID int64) (APIRequestCounts, error) {
	type row struct {
		Month    date.Date `db:"month"`
		Requests int64     `db:"requests"`
	}
	this := startOfMonth(models.Today(ctx))
	last := this.AddMonths(-1)
	rows, err := db.Table("api_request_counts").Select("month", "requests").
		WhereEq("account_id", accountID).WhereIn("month", []any{this, last}).Get[row](ctx)
	if err != nil {
		return APIRequestCounts{}, fmt.Errorf("api requests of account %d: %w", accountID, err)
	}
	var out APIRequestCounts
	for _, r := range rows {
		if r.Month == this {
			out.ThisMonth = r.Requests
		} else {
			out.LastMonth = r.Requests
		}
	}
	return out, nil
}

type UserAccount struct {
	MCPDisabled  bool              `json:"-"`
	MembershipID int64             `json:"-"`
	ID           int64             `json:"id"`
	Name         string            `json:"name"`
	Identities   models.Identities `json:"identities"`
	Role         models.Role       `json:"role"`
	Sections     []models.Section  `json:"sections"`
	Default      bool              `json:"default"`
}

func UserAccountsOf(ctx context.Context, userID int64) ([]UserAccount, error) {
	type row struct {
		models.Membership
		Name        string
		MCPDisabled bool
		Identities  *db.JSON[models.Identities]
	}
	memberships, err := model.Query[models.Membership]().Scope(models.AcceptedMemberships(userID)).
		Join("accounts", "accounts.id", "=", "memberships.account_id").
		LeftJoin("companies", "companies.account_id", "=", "memberships.account_id").
		OrderBy("id").
		Select("id", "account_id", "role", "sections", "is_default", "accounts.name", "accounts.mcp_disabled", "companies.identities").Get[row](ctx)
	if err != nil {
		return nil, fmt.Errorf("accounts of user %d: %w", userID, err)
	}
	out := make([]UserAccount, 0, len(memberships))
	for _, m := range memberships {
		ids := models.Identities{}
		if m.Identities != nil {
			ids = m.Identities.V
		}
		out = append(out, UserAccount{
			MembershipID: m.ID, MCPDisabled: m.MCPDisabled,
			ID: m.AccountID, Name: m.Name, Identities: ids, Role: m.Role,
			Sections: models.ViewableSections(models.WithMembership(ctx, m.Membership)), Default: m.IsDefault,
		})
	}
	return out, nil
}

type APIAccount struct {
	ID               int64                   `json:"id"`
	Name             string                  `json:"name"`
	Role             models.Role             `json:"role"`
	Sections         []models.Section        `json:"sections"`
	WritableSections []models.Section        `json:"writable_sections"`
	Country          string                  `json:"country"`
	LocalCurrency    string                  `json:"local_currency"`
	TimeZone         string                  `json:"time_zone"`
	VatRates         []models.VatRate        `json:"vat_rates"`
	Company          models.Company          `json:"company"`
	DocumentSettings models.DocumentSettings `json:"document_settings"`
	CreatedAt        time.Time               `json:"created_at"`
}

func APIAccountOf(ctx context.Context) (APIAccount, error) {
	m, _ := models.CurrentMembership(ctx)
	account, err := model.Find[models.Account](ctx, m.AccountID)
	if err != nil {
		return APIAccount{}, fmt.Errorf("account %d: %w", m.AccountID, err)
	}
	company, err := CompanyOf(ctx, m.AccountID)
	if err != nil {
		return APIAccount{}, err
	}
	settings, err := DocumentSettingsOf(ctx, m.AccountID)
	if err != nil {
		return APIAccount{}, err
	}
	writable := []models.Section{}
	for _, s := range models.AllSections {
		if models.Can(ctx, models.ChangeSection(s)) {
			writable = append(writable, s)
		}
	}
	return APIAccount{
		ID: account.ID, Name: account.Name, Role: m.Role,
		Sections: models.ViewableSections(ctx), WritableSections: writable,
		Country: company.Country, LocalCurrency: CountryCurrency(company.Country),
		TimeZone: models.AccountLocation(ctx).String(), VatRates: VatRates(ctx, company.Country),
		Company: company, DocumentSettings: settings, CreatedAt: account.CreatedAt,
	}, nil
}

func startOfMonth(d date.Date) date.Date {
	return date.Date{Year: d.Year, Month: d.Month, Day: 1}
}

func newClientID() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
