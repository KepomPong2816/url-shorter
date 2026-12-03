package apitokens

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreToken struct {
	Name          string `json:"name"`
	ExpiresInDays *int   `json:"expires_in_days"`
}

func (f *StoreToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(100)).Label("token name"),
		rule.Field(&f.ExpiresInDays, rule.Min(1), rule.Max(365)).Label("expiration days"),
	)
}

func User(r *web.Request) (*models.User, error) {
	return actions.AuthenticateBearerToken(r, r.Header.Get("Authorization"))
}

func Me(r *web.Request) *web.Response {
	return web.JSON(map[string]any{
		"data": models.CurrentUser(r),
	})
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	tokens, err := model.Query[models.APIToken]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Latest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tokens/Index", inertia.Props{
		"tokens": tokens,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreToken]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_, plain, err := actions.CreateAPIToken(r, user.ID, form.Name, form.ExpiresInDays)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "plainTextToken", plain)
	inertia.Flash(r, "toast", "API token created. Copy it now — it won't be shown again.")

	return web.RedirectRoute("tokens.index")
}

func Destroy(r *web.Request) *web.Response {
	token, err := model.FromRoute[models.APIToken](r, "token")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteAPIToken(&token)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "API token revoked.")

	return web.RedirectRoute("tokens.index")
}
