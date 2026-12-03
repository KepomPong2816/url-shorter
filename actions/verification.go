package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

const verificationLinkMinutes = 60

func SendVerificationEmail(r *web.Request, user *models.User) error {
	return auth.SendVerificationLinkWith(r, user, func(ctx context.Context, u *models.User, link string) error {
		return mail.To(u).Send(ctx, mails.VerifyEmail{
			Name:    u.Name,
			URL:     link,
			Minutes: verificationLinkMinutes,
		})
	})
}
