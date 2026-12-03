package registrations

import (
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Register struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	if guestToken, ok := r.Session().Pull[string]("guest_token"); ok && guestToken != "" {
		if err := actions.ClaimGuestLinks(r, user.ID, guestToken); err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.SendVerificationEmail(r, &user); err != nil {
		slog.WarnContext(r, "failed to send verification email on registration", "user_id", user.ID, "error", err)
		inertia.Flash(r, "error", "Your account was created, but we couldn't send the verification email right now. Please check mail settings or click Resend.")
		inertia.Flash(r, "toast", "Account created, but verification email could not be delivered yet.")
		return web.RedirectRoute("verification.notice")
	}

	inertia.Flash(r, "status", "We've sent a verification link to your email address. Please check your inbox.")
	inertia.Flash(r, "toast", "Account created! Please check your email to activate your account.")

	return web.RedirectRoute("verification.notice")
}
