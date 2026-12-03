package linkstatus

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StatusInput struct {
	IsActive *bool `json:"is_active"`
}

func Update(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateLink(&link)); err != nil {
		return web.Fail(err)
	}

	input, err := r.Bind[StatusInput]()
	if err != nil {
		return web.Fail(err)
	}

	nextState := !link.IsActive
	if input.IsActive != nil {
		nextState = *input.IsActive
	}

	if err := model.Update(r, &link, db.Values{"is_active": nextState}); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateLinkCache(r, link.Slug)

	if nextState {
		inertia.Flash(r, "toast", "Link enabled.")
	} else {
		inertia.Flash(r, "toast", "Link disabled.")
	}

	return web.Back()
}
