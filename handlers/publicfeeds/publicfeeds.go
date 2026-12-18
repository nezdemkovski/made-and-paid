package publicfeeds

import (
	"go.laravel.com/web"

	"app/actions"
	"app/support/feeds"
)

type FeedQuery struct {
	Token string `json:"token"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[FeedQuery]()
	if err != nil {
		return web.Fail(err)
	}
	xml, err := actions.Feed(r, actions.FeedName(r.PathValue("feed")), q.Token)
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(xml).WithHeader("Content-Type", feeds.ContentType)
}
