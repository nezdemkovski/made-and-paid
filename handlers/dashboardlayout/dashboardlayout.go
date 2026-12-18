package dashboardlayout

import (
	"go.laravel.com/web"

	"app/actions"
	"app/support/toast"
)

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DashboardLayoutForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveDashboardLayout(r, form.Widgets); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DASHBOARD_SAVED")
	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.ResetDashboardLayout(r); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "DASHBOARD_RESET")
	return web.RedirectRoute("dashboard")
}
