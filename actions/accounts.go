package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/identity"
	"app/jobs/cleanup"
	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/tax/country"
)

const MaxOwnAccounts = 5

var (
	errAccountLimit                    = apierr.BadRequest("ACCOUNT_LIMIT", "You can own at most 5 accounts")
	errAccountRegistrationNumberExists = apierr.Conflict("ACCOUNT_REGISTRATION_NUMBER_EXISTS", "You already have an account with this registration number")
)

type AccountProfile struct {
	Name       string
	Street     *string
	City       *string
	Zip        *string
	Country    string
	TimeZone   string
	Identities models.Identities
	VatNo      *string
	VatMode    models.VatMode
}

func CreateAccount(ctx context.Context, e identity.UserRegistered) error {
	_, err := createAccount(ctx, e.UserID, e.Email, e.Name, true, models.Company{Country: e.Country, TimeZone: e.TimeZone, VatMode: models.VatModeNonPayer})
	return err
}

func createAccount(ctx context.Context, userID int64, email, name string, isDefault bool, company models.Company) (models.Account, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Account, error) {
		if !isDefault {
			current, err := model.Query[models.User]().LockForUpdate().Find(ctx, userID)
			if err != nil {
				return models.Account{}, err
			}
			if err := checkNewAccount(ctx, userID, company.Country, company.Identities.V); err != nil {
				return models.Account{}, err
			}
			email = current.Email
			company.Email = &email
		}
		account := models.Account{Name: name}
		if err := model.Create(ctx, &account); err != nil {
			return models.Account{}, fmt.Errorf("create account: %w", err)
		}
		now := date.Now(ctx)
		owner := models.Membership{
			AccountID: account.ID, UserID: &userID, Email: email, Role: models.RoleOwner,
			Sections: db.NewJSON(models.DefaultSections), IsDefault: isDefault, InvitedAt: now, AcceptedAt: &now,
		}
		if err := model.Create(ctx, &owner); err != nil {
			return models.Account{}, err
		}
		company.AccountID = account.ID
		if company.TimeZone == "" {
			company.TimeZone = models.CompanyDefaults[company.Country].TimeZone
		}
		return account, model.Create(ctx, &company)
	})
}

func checkOwnershipLimit(ctx context.Context, userID int64) error {
	owned, err := model.Query[models.Membership]().WhereEq("user_id", userID).WhereEq("role", models.RoleOwner).Count(ctx)
	if err != nil {
		return err
	}
	if owned >= MaxOwnAccounts {
		return errAccountLimit
	}
	return nil
}

func checkNewAccount(ctx context.Context, userID int64, country string, ids models.Identities) error {
	if err := checkOwnershipLimit(ctx, userID); err != nil {
		return err
	}
	if match, ok := registrationMatch(country, RegistrationCode(ids)); ok {
		taken, err := db.Table("memberships").Join("companies", "companies.account_id", "=", "memberships.account_id").
			WhereEq("memberships.user_id", userID).WhereNotNull("memberships.accepted_at").
			WhereEq("companies.country", country).WhereJSONContains("companies.identities", match).Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return errAccountRegistrationNumberExists
		}
	}
	return nil
}

func CreateOwnAccount(ctx context.Context, user models.User, p AccountProfile) (models.Account, error) {
	if err := checkIdentities(ctx, p.Country, p.Identities); err != nil {
		return models.Account{}, err
	}
	vatNo := p.VatNo
	if !CompanyAcceptsVATID(p.Country, p.VatMode) {
		vatNo = nil
	}
	account, err := createAccount(ctx, user.ID, user.Email, p.Name, false, models.Company{
		Street: p.Street, City: p.City, Zip: p.Zip, Country: p.Country, TimeZone: p.TimeZone,
		Identities: db.NewJSON(NormalizedIdentities(p.Country, p.Identities)), VatNo: vatNo, VatMode: p.VatMode,
	})
	if errors.Is(err, errAccountRegistrationNumberExists) {
		return account, errAccountRegistrationNumberExists.On(fmt.Sprintf("identities.%d.code", registrationIndex(p.Country, p.Identities)))
	}
	return account, err
}

func AcceptInvitation(ctx context.Context, token string, userID int64, email string) (bool, error) {
	updated, err := model.Query[models.Membership]().
		WhereEq("invite_token_hash", HashToken(token)).WhereEq("email", email).WhereNull("user_id").
		Update(ctx, db.Values{"user_id": userID, "accepted_at": date.Now(ctx), "invite_token_hash": nil})
	return updated > 0, err
}

func InvitationAllows(ctx context.Context, token, email string) (bool, error) {
	if token == "" {
		return false, nil
	}
	return model.Query[models.Membership]().
		WhereEq("invite_token_hash", HashToken(token)).WhereEq("email", email).WhereNull("user_id").
		Exists(ctx)
}

func NewInvitationToken() (token, hashed string) {
	token = rand.Text()
	return token, HashToken(token)
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type AccountChoice struct {
	ID         int64                      `json:"id" db:"id"`
	Name       string                     `json:"name" db:"name"`
	Country    string                     `json:"country" db:"country"`
	Identities db.JSON[models.Identities] `json:"identities" db:"identities"`
	VatNo      *string                    `json:"-" db:"vat_no"`
	VatMode    models.VatMode             `json:"-" db:"vat_mode"`
	Role       models.Role                `json:"role" db:"role"`
	Current    bool                       `json:"current" db:"-"`
	Default    bool                       `json:"default" db:"is_default"`
}

type CurrentAccount struct {
	Capabilities        CountryCapabilities `json:"capabilities"`
	ID                  int64               `json:"id"`
	Name                string              `json:"name"`
	Role                models.Role         `json:"role"`
	Sections            []models.Section    `json:"sections"`
	TimeZone            string              `json:"time_zone"`
	LocalCurrency       string              `json:"local_currency"`
	Country             string              `json:"country"`
	VatPayer            bool                `json:"vat_payer"`
	TaxNumberDue        bool                `json:"tax_number_due"`
	TaxNumberDueContext string              `json:"tax_number_due_context,omitempty"`
}

var AccountChoices = laravel.Once(func(ctx context.Context) ([]AccountChoice, error) {
	user := models.CurrentUser(ctx)
	if user == nil {
		return nil, nil
	}
	out, err := db.Table("memberships").
		Join("accounts", "accounts.id", "=", "memberships.account_id").
		Join("companies", "companies.account_id", "=", "memberships.account_id").
		Select("accounts.id", "accounts.name", "companies.country", "companies.identities", "companies.vat_no", "companies.vat_mode", "memberships.role", "memberships.is_default").
		WhereEq("memberships.user_id", user.ID).WhereNotNull("memberships.accepted_at").
		OrderBy("memberships.id").Get[AccountChoice](ctx)
	if err != nil {
		return nil, fmt.Errorf("accounts of user %d: %w", user.ID, err)
	}
	currentAccountID := models.CurrentAccountID(ctx)
	for i := range out {
		out[i].Current = out[i].ID == currentAccountID
	}
	return out, nil
})

func CurrentAccountOf(ctx context.Context) (*CurrentAccount, error) {
	choices, err := AccountChoices(ctx)
	if err != nil {
		return nil, err
	}
	for _, account := range choices {
		if !account.Current {
			continue
		}
		due := taxNumberDue(account.Country, account.VatNo, account.Identities.V)
		var dueContext string
		if due {
			dueContext = documents.TaxNumberDueContext(account.Country, account.VatMode)
		}
		return &CurrentAccount{
			ID: account.ID, Name: account.Name, Role: account.Role, Sections: models.ViewableSections(ctx),
			TimeZone: models.AccountLocation(ctx).String(), LocalCurrency: CountryCurrency(account.Country), Country: account.Country, Capabilities: CapabilitiesFor(account.Country),
			VatPayer:     account.VatMode == models.VatModeVatPayer,
			TaxNumberDue: due, TaxNumberDueContext: dueContext,
		}, nil
	}
	return nil, nil
}

func companyTaxNumberDue(c models.Company) bool {
	return taxNumberDue(c.Country, c.VatNo, c.Identities.V)
}

func supplierTaxNumberDue(s models.PartySnapshot) bool {
	return taxNumberDue(ValueOr(s.Country, ""), s.VatNo, s.Identities)
}

func taxNumberDue(code string, vatNo *string, ids models.Identities) bool {
	kind, ok := country.TaxScopedType(code)
	return ok && blank(vatNo) && ids.Code(kind.Key) == ""
}

var errOwnsAccounts = apierr.Conflict("USER_OWNS_ACCOUNTS", "Close the accounts you own or hand them over first")

func AssertOwnsNoAccount(ctx context.Context, userID int64) error {
	owns, err := model.Query[models.Membership]().WhereEq("user_id", userID).WhereEq("role", models.RoleOwner).Exists(ctx)
	if err != nil {
		return err
	}
	if owns {
		return errOwnsAccounts
	}
	return nil
}

var errOwnerCannotLeave = apierr.Conflict("OWNER_CANNOT_LEAVE", "Hand the account over or close it instead of leaving it")

func LeaveAccount(ctx context.Context, m models.Membership) (loginDeleted bool, err error) {
	if m.Role == models.RoleOwner {
		return false, errOwnerCannotLeave
	}
	return RemoveMembership(ctx, m)
}

func RemoveMembership(ctx context.Context, m models.Membership) (loginDeleted bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		m, err := findForUpdate[models.Membership](ctx, m.AccountID, m.ID)
		if err != nil {
			return err
		}
		if m.Role == models.RoleOwner {
			return errOwnerCannotLeave
		}
		if err := model.Delete(ctx, &m); err != nil {
			return err
		}
		if m.UserID == nil {
			return nil
		}
		deleted, err := deleteLoginsWithoutAccount(ctx, *m.UserID)
		loginDeleted = len(deleted) > 0
		return err
	})
	return loginDeleted, err
}

func deleteLoginsWithoutAccount(ctx context.Context, userIDs ...int64) ([]int64, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	locked, err := model.Query[models.User]().WhereIn("id", userIDs).OrderBy("id").LockForUpdate().Pluck[int64](ctx, "id")
	if err != nil {
		return nil, err
	}
	var deleted []int64
	for _, id := range locked {
		has, err := model.Query[models.Membership]().WhereEq("user_id", id).Exists(ctx)
		if err != nil {
			return nil, err
		}
		if has {
			continue
		}
		if err := identity.DeleteUser(ctx, id); err != nil {
			return nil, fmt.Errorf("delete login %d: %w", id, err)
		}
		deleted = append(deleted, id)
	}
	return deleted, nil
}

func CloseAccount(ctx context.Context, accountID, userID int64) (signedOut bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Query[models.Account]().LockForUpdate().Find(ctx, accountID)
		if db.IsNotFound(err) {
			return ErrAccountNotFound
		}
		if err != nil {
			return err
		}
		members, err := model.Query[models.Membership]().WhereEq("account_id", accountID).OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(members, func(m models.Membership) bool {
			return m.UserID != nil && *m.UserID == userID && m.Role == models.RoleOwner
		}) {
			return ErrAccountNotFound
		}
		protected, err := db.Table("document_archive").WhereEq("account_id", accountID).Exists(ctx)
		if err != nil {
			return err
		}
		if protected {
			return apierr.Conflict("DOCUMENT_ARCHIVE_PROTECTED", "Export retained documents and contact the operator before closing this account.")
		}
		logins := make([]int64, 0, len(members))
		for _, m := range members {
			if m.UserID == nil {
				continue
			}
			logins = append(logins, *m.UserID)
			if *m.UserID == userID && m.IsDefault {
				signedOut = true
			}
		}
		if _, err := model.Query[models.Deal]().WhereEq("account_id", accountID).Delete(ctx); err != nil {
			return fmt.Errorf("deals of account %d: %w", accountID, err)
		}
		if _, err := model.Query[models.Account]().WhereEq("id", accountID).Delete(ctx); err != nil {
			return fmt.Errorf("close account %d: %w", accountID, err)
		}
		deleted, err := deleteLoginsWithoutAccount(ctx, logins...)
		if err != nil {
			return err
		}
		if slices.Contains(deleted, userID) {
			signedOut = true
		}
		return cleanup.Schedule(ctx, cleanup.Delete{Path: filesDirectory(accountID), Directory: true})
	})
	return signedOut, err
}
