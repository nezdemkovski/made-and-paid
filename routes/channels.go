package routes

import (
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("accounts.{account}", accountMember)
}

func accountMember(r *web.Request, user *models.User) (bool, error) {
	id, err := strconv.ParseInt(r.PathValue("account"), 10, 64)
	if err != nil {
		return false, nil
	}
	_, ok, err := models.MembershipOf(r, user.ID, id)
	return ok, err
}
