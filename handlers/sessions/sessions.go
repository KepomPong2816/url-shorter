package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	ipLimit := rate.PerMinute(20)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	ipKey := "login-ip:" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On(
				"email",
				"Too many login attempts. Please try again in :seconds seconds.",
			))
		}
		return web.Fail(err)
	}

	if _, err := rate.Check(r, ipKey, ipLimit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On(
				"email",
				"Too many login attempts from your IP. Please try again in :seconds seconds.",
			))
		}
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		if _, failed := errors.AsType[*web.InputError](err); failed {
			if hitErr := rate.Hit(r, key, limit); hitErr != nil {
				return web.Fail(hitErr)
			}
			if hitErr := rate.Hit(r, ipKey, ipLimit); hitErr != nil {
				return web.Fail(hitErr)
			}
		}
		return web.Fail(err)
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	if user := models.CurrentUser(r); user != nil {
		if guestToken, ok := r.Session().Pull[string]("guest_token"); ok && guestToken != "" {
			if err := actions.ClaimGuestLinks(r, user.ID, guestToken); err != nil {
				return web.Fail(err)
			}
		}
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
