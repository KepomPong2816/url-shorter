package verification

import (
	"errors"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("Auth/VerifyEmail", inertia.Props{
		"email": user.Email,
	})
}

func Resend(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := actions.SendVerificationEmail(r, user); err != nil {
		slog.WarnContext(r, "failed to resend verification email", "user_id", user.ID, "error", err)
		inertia.Flash(r, "error", "Could not send verification email right now. Please check mail configuration and try again.")
		inertia.Flash(r, "toast", "Failed to send verification email.")
		return web.RedirectRoute("verification.notice")
	}

	inertia.Flash(r, "status", "A fresh verification link has been sent to your email address.")
	inertia.Flash(r, "toast", "Verification email resent.")

	return web.RedirectRoute("verification.notice")
}

func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		inertia.Flash(r, "error", "That verification link has expired or is invalid. Please request a new one.")
		return web.RedirectRoute("verification.notice")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Your email has been verified! Welcome.")

	return auth.RedirectIntendedRoute("dashboard")
}
