package tags

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreTag struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (f *StoreTag) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Min(1), rule.Max(50)).Label("tag name"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTag]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	name := strings.TrimSpace(form.Name)
	slug := actions.SlugifyLabel(name)

	exists, err := model.Query[models.Tag]().
		WhereEq("user_id", user.ID).
		WhereEq("slug", slug).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("name", "You already have a tag with this name.")
	}

	tag := models.Tag{
		UserID: user.ID,
		Name:   name,
		Slug:   slug,
		Color:  actions.NormalizeColor(form.Color, "slate"),
	}
	if err := model.Create(r, &tag); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tag created.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageTag(&tag)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &tag); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Tag deleted.")

	return web.Back()
}
