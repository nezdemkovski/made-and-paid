package mcpapprovals

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("approval")
	if err != nil {
		return web.Fail(err)
	}
	a, err := actions.MCPApprovalOf(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("MCPApprovals/Show", inertia.Props{"approval": a}).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer").WithHeader("X-Frame-Options", "DENY")
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("approval")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.MCPApprovalForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DecideMCPApproval(r, id, form.Approve); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("mcp-approvals.show", "approval", id)
}
