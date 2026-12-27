package actions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/identity"
	"app/languages"
	"app/mails"
	"app/models"
	"app/support/apierr"
)

const transferValidFor = 24 * time.Hour

var (
	ErrTransferNotFound      = apierr.NotFound("OWNERSHIP_TRANSFER_NOT_FOUND", "The ownership transfer is not valid")
	errSameOwner             = apierr.BadRequest("OWNERSHIP_SAME_OWNER", "You already own the account").On("email")
	errTransferPasswordNeeds = apierr.BadRequest("OWNERSHIP_PASSWORD_REQUIRED", "Choose a password").On("password")
	errTransferSignOutFirst  = apierr.Conflict("OWNERSHIP_SIGN_OUT_FIRST", "Sign out first: someone else is signed in in this browser")
	errNewOwnerWithoutLogin  = apierr.Conflict("OWNERSHIP_NO_LOGIN", "The new owner has no login")
)

type PendingTransfer struct {
	ID                int64     `json:"id"`
	Email             string    `json:"email"`
	ExpiresAt         time.Time `json:"expires_at"`
	OwnerConfirmed    bool      `json:"owner_confirmed"`
	NewOwnerConfirmed bool      `json:"new_owner_confirmed"`
}

type TransferView struct {
	PendingTransfer
	AccountName  string              `json:"account_name"`
	Side         models.TransferSide `json:"side"`
	Completed    bool                `json:"completed"`
	NeedsLogin   bool                `json:"needs_login"`
	SignOutFirst bool                `json:"sign_out_first"`
}

type TransferRequest struct {
	Transfer PendingTransfer
	Emailed  bool
	OwnerURL string
	NewURL   string
}

func pendingOf(t models.OwnershipTransfer) PendingTransfer {
	return PendingTransfer{
		ID: t.ID, Email: t.Email, ExpiresAt: t.ExpiresAt,
		OwnerConfirmed: t.OwnerConfirmedAt != nil, NewOwnerConfirmed: t.NewOwnerConfirmedAt != nil,
	}
}

func PendingTransferOf(ctx context.Context, accountID int64) (*PendingTransfer, error) {
	t, err := model.Query[models.OwnershipTransfer]().WhereEq("account_id", accountID).WhereNull("completed_at").
		WhereGt("expires_at", date.Now(ctx)).OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p := pendingOf(t)
	return &p, nil
}

func RequestTransfer(ctx context.Context, accountID int64, from models.User, email string) (TransferRequest, error) {
	if email == from.Email {
		return TransferRequest{}, errSameOwner
	}
	ownerToken, ownerHash := NewInvitationToken()
	newToken, newHash := NewInvitationToken()
	t := models.OwnershipTransfer{
		AccountID: accountID, FromUserID: &from.ID, Email: email, OwnerTokenHash: ownerHash, NewOwnerTokenHash: newHash,
		ExpiresAt: date.Now(ctx).Add(transferValidFor),
	}
	var account models.Account
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		account, err = model.Query[models.Account]().LockForUpdate().Find(ctx, accountID)
		if err != nil {
			return err
		}
		owner, err := model.Query[models.Membership]().WhereEq("account_id", accountID).WhereEq("user_id", from.ID).WhereEq("role", models.RoleOwner).Exists(ctx)
		if err != nil {
			return err
		}
		if !owner {
			return ErrTransferNotFound
		}
		if err := CancelTransfer(ctx, accountID); err != nil {
			return err
		}
		return model.Create(ctx, &t)
	})
	if err != nil {
		return TransferRequest{}, err
	}
	req := TransferRequest{Transfer: pendingOf(t)}
	if req.OwnerURL, err = sharedRoute(ctx, "public-ownership-transfers.show", "token", ownerToken); err != nil {
		return TransferRequest{}, err
	}
	if req.NewURL, err = sharedRoute(ctx, "public-ownership-transfers.show", "token", newToken); err != nil {
		return TransferRequest{}, err
	}
	ownerLanguage, err := recipientLanguage(ctx, from.Email)
	if err != nil {
		return req, err
	}
	newLanguage, err := recipientLanguage(ctx, email)
	if err != nil {
		return req, err
	}
	ownerErr := notifyByMail(languages.In(ctx, ownerLanguage), from.Email, mails.OwnershipRequest{Account: account.Name, NewOwner: email, URL: req.OwnerURL})
	newErr := notifyByMail(languages.In(ctx, newLanguage), email, mails.OwnershipOffer{From: from.Name, Account: account.Name, URL: req.NewURL})
	req.Emailed = ownerErr == nil && newErr == nil
	return req, errors.Join(ownerErr, newErr)
}

func CancelTransfer(ctx context.Context, accountID int64) error {
	_, err := model.Query[models.OwnershipTransfer]().WhereEq("account_id", accountID).WhereNull("completed_at").Delete(ctx)
	return err
}

func transferByToken(ctx context.Context, token string, lock bool) (models.OwnershipTransfer, models.TransferSide, error) {
	hash := HashToken(token)
	q := model.Query[models.OwnershipTransfer]().
		WhereGroup(func(q *model.Builder[models.OwnershipTransfer]) *model.Builder[models.OwnershipTransfer] {
			return q.WhereEq("owner_token_hash", hash).OrWhereEq("new_owner_token_hash", hash)
		})
	if lock {
		_, err := model.Query[models.Account]().WhereIn("id", q.Select("account_id")).LockForUpdate().First(ctx)
		if err != nil {
			return models.OwnershipTransfer{}, "", notFound[models.OwnershipTransfer](err)
		}
		q = q.LockForUpdate()
	} else {
		q = q.With("account")
	}
	t, err := q.First(ctx)
	if db.IsNotFound(err) || err == nil && t.CompletedAt == nil && !t.ExpiresAt.After(date.Now(ctx)) {
		return t, "", ErrTransferNotFound
	}
	if err != nil {
		return t, "", err
	}
	side := models.TransferSideNewOwner
	if t.OwnerTokenHash == hash {
		side = models.TransferSideOwner
	}
	return t, side, nil
}

func TransferViewOf(ctx context.Context, token string) (TransferView, error) {
	t, side, err := transferByToken(ctx, token, false)
	if err != nil {
		return TransferView{}, err
	}
	hasLogin, err := model.Query[models.User]().WhereEq("email", t.Email).Exists(ctx)
	if err != nil {
		return TransferView{}, err
	}
	return TransferView{
		PendingTransfer: pendingOf(t), AccountName: t.Account.Name, Side: side, Completed: t.CompletedAt != nil,
		NeedsLogin:   side == models.TransferSideNewOwner && !hasLogin,
		SignOutFirst: side == models.TransferSideNewOwner && !hasLogin && models.CurrentUser(ctx) != nil,
	}, nil
}

func ConfirmTransfer(ctx context.Context, token, name, password string) (*models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		t, side, err := transferByToken(ctx, token, true)
		if err != nil || t.CompletedAt != nil {
			return nil, err
		}
		var created *models.User
		now := date.Now(ctx)
		column := "owner_confirmed_at"
		if side == models.TransferSideNewOwner {
			column = "new_owner_confirmed_at"
			if created, err = newOwnerLogin(ctx, t.Email, name, password); err != nil {
				return nil, err
			}
		}
		if err := model.Update(ctx, &t, db.Values{column: now}); err != nil {
			return nil, err
		}
		if t.OwnerConfirmedAt == nil || t.NewOwnerConfirmedAt == nil {
			return created, nil
		}
		return created, completeTransfer(ctx, t)
	})
}

func newOwnerLogin(ctx context.Context, email, name, password string) (*models.User, error) {
	exists, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
	if err != nil || exists {
		return nil, err
	}
	if models.CurrentUser(ctx) != nil {
		return nil, errTransferSignOutFirst
	}
	if password == "" {
		return nil, errTransferPasswordNeeds
	}
	if name == "" {
		name = email
	}
	user, err := identity.CreateUser(ctx, name, email, password)
	return &user, err
}

func completeTransfer(ctx context.Context, t models.OwnershipTransfer) error {
	users, err := model.Query[models.User]().WhereEq("email", t.Email).OrWhereEq("id", t.FromUserID).
		OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return err
	}
	var newOwner models.User
	for _, user := range users {
		if user.Email == t.Email {
			newOwner = user
		}
	}
	if newOwner.ID == 0 {
		return errNewOwnerWithoutLogin
	}
	if t.FromUserID == nil || *t.FromUserID == newOwner.ID {
		return ErrTransferNotFound
	}
	if err := checkOwnershipLimit(ctx, newOwner.ID); err != nil {
		return err
	}
	current, err := model.Query[models.Membership]().WhereEq("account_id", t.AccountID).WhereEq("role", models.RoleOwner).WhereEq("user_id", *t.FromUserID).Exists(ctx)
	if err != nil {
		return err
	}
	if !current {
		return ErrTransferNotFound
	}
	isDefault, err := model.Query[models.Membership]().WhereEq("account_id", t.AccountID).WhereEq("user_id", newOwner.ID).WhereEq("is_default", true).Exists(ctx)
	if err != nil {
		return err
	}
	_, err = model.Query[models.Membership]().WhereEq("account_id", t.AccountID).
		WhereGroup(func(q *model.Builder[models.Membership]) *model.Builder[models.Membership] {
			return q.WhereEq("role", models.RoleOwner).OrWhereEq("user_id", newOwner.ID).OrWhereEq("email", t.Email)
		}).Delete(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx)
	owner := models.Membership{
		AccountID: t.AccountID, UserID: &newOwner.ID, Email: newOwner.Email, Role: models.RoleOwner, IsDefault: isDefault,
		Sections: db.NewJSON(models.DefaultSections), InvitedAt: now, AcceptedAt: &now,
	}
	if err := model.Create(ctx, &owner); err != nil {
		return err
	}
	if err := model.Update(ctx, &t, db.Values{"completed_at": now}); err != nil {
		return err
	}
	_, err = deleteLoginsWithoutAccount(ctx, *t.FromUserID)
	return err
}
