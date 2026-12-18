package users

import (
	"time"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type User struct {
	ID        int64                 `json:"id"`
	Name      string                `json:"name"`
	Email     string                `json:"email"`
	Accounts  []actions.UserAccount `json:"accounts"`
	CreatedAt time.Time             `json:"created_at"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	accounts, err := actions.UserAccountsOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(User{ID: user.ID, Name: user.Name, Email: user.Email, Accounts: accounts, CreatedAt: user.CreatedAt})
}
