package tags

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	tags, err := actions.TagUsagesOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Tags/Index", inertia.Props{"tags": tags, "colors": models.TagColors})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.TagForm]()
	if err != nil {
		return web.Fail(err)
	}
	t, err := actions.StoreTag(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "createdSettingId", t.ID)
	toast.FlashWith(r, "TAG_CREATED", map[string]any{"name": t.Name})
	return web.RedirectRoute("tags.index")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.TagForm]()
	if err != nil {
		return web.Fail(err)
	}
	tag, err := actions.FromRoute[models.Tag](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateTag(r, models.CurrentAccountID(r), tag.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "TAG_SAVED")
	return web.RedirectRoute("tags.index")
}

func Destroy(r *web.Request) *web.Response {
	tag, err := actions.FromRoute[models.Tag](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteTag(r, models.CurrentAccountID(r), tag.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "TAG_DELETED")
	return web.RedirectRoute("tags.index")
}
