package domainverifications

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	domain, err := model.FromRoute[models.CustomDomain](r, "domain")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageCustomDomain(&domain)); err != nil {
		return web.Fail(err)
	}

	verified, err := actions.VerifyCustomDomain(r, &domain)
	if err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{
			"data":     domain,
			"verified": verified,
		})
	}

	if verified {
		inertia.Flash(r, "toast", "Domain DNS verified successfully.")
	} else {
		inertia.Flash(r, "toast", "DNS verification failed. Check the TXT or CNAME record and try again.")
	}

	return web.Back()
}
