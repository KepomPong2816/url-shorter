package domains

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreDomain struct {
	Domain string `json:"domain"`
}

func (f *StoreDomain) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Domain, rule.Required, rule.Max(255)).Label("domain"),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	items, err := model.Query[models.CustomDomain]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Latest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cnameTarget := actions.CNAMEVerificationTarget(r)

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{
			"data":         items,
			"cname_target": cnameTarget,
		})
	}

	return inertia.Render("Settings/Domains", inertia.Props{
		"domains":     items,
		"cnameTarget": cnameTarget,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreDomain]()
	if err != nil {
		return web.Fail(err)
	}

	normalized, valErr := actions.ValidateCustomDomainHostname(r, form.Domain)
	if valErr != nil {
		return web.Invalid("domain", valErr.Error())
	}

	user := models.CurrentUser(r)

	ownedExists, err := db.Table("custom_domains").
		WhereEq("user_id", user.ID).
		WhereEq("domain", normalized).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if ownedExists {
		return web.Invalid("domain", "You have already registered this custom domain.")
	}

	verifiedExists, err := db.Table("custom_domains").
		WhereEq("domain", normalized).
		WhereEq("status", models.DomainStatusVerified).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if verifiedExists {
		return web.Invalid("domain", "This custom domain has already been verified by another account.")
	}

	domain, err := actions.CreateCustomDomain(r, user.ID, normalized)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("domain", "You have already registered this custom domain.")
		}
		return web.Fail(err)
	}

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{
			"data": domain,
		}).WithStatus(http.StatusCreated)
	}

	inertia.Flash(r, "toast", "Custom domain added. Configure your DNS record and click Verify DNS.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	domain, err := model.FromRoute[models.CustomDomain](r, "domain")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageCustomDomain(&domain)); err != nil {
		return web.Fail(err)
	}

	affectedSlugs := actions.SlugsForCustomDomain(r, domain.ID)

	if err := model.Delete(r, &domain); err != nil {
		return web.Fail(err)
	}

	if len(affectedSlugs) > 0 {
		actions.InvalidateLinkCache(r, affectedSlugs...)
	}

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.NoContent()
	}

	inertia.Flash(r, "toast", "Custom domain removed.")
	return web.Back()
}
