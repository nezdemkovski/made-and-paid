package toast

import (
	"crypto/rand"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Toast struct {
	ID     string         `json:"id"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

func Flash(r *web.Request, code string) {
	inertia.Flash(r, "toast", Toast{ID: rand.Text(), Code: code})
}

func FlashWith(r *web.Request, code string, params map[string]any) {
	inertia.Flash(r, "toast", Toast{ID: rand.Text(), Code: code, Params: params})
}
