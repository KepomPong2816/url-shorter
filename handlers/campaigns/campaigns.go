package campaigns

import (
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

type StoreCampaign struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Color       string  `json:"color"`
}

func (f *StoreCampaign) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Min(2), rule.Max(100)).Label("campaign name"),
		rule.Field(&f.Description, rule.Max(255)).Label("description"),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	campaigns, err := model.Query[models.Campaign]().
		WhereEq("user_id", user.ID).
		WithCount("links").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tags, err := model.Query[models.Tag]().
		WhereEq("user_id", user.ID).
		WithCount("links").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Campaigns/Index", inertia.Props{
		"campaigns": campaigns,
		"tags":      tags,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCampaign]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	name := strings.TrimSpace(form.Name)
	slug := actions.SlugifyLabel(name)

	exists, err := model.Query[models.Campaign]().
		WhereEq("user_id", user.ID).
		WhereEq("slug", slug).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("name", "You already have a campaign with this name.")
	}

	campaign := models.Campaign{
		UserID:      user.ID,
		Name:        name,
		Slug:        slug,
		Description: form.Description,
		Color:       actions.NormalizeColor(form.Color, "indigo"),
	}
	if err := model.Create(r, &campaign); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Campaign created.")

	return web.RedirectRoute("campaigns.index")
}

func Update(r *web.Request) *web.Response {
	campaign, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageCampaign(&campaign)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreCampaign]()
	if err != nil {
		return web.Fail(err)
	}

	name := strings.TrimSpace(form.Name)
	slug := actions.SlugifyLabel(name)

	exists, err := model.Query[models.Campaign]().
		WhereEq("user_id", campaign.UserID).
		WhereEq("slug", slug).
		WhereNe("id", campaign.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("name", "You already have a campaign with this name.")
	}

	if err := model.Update(r, &campaign, db.Values{
		"name":        name,
		"slug":        slug,
		"description": form.Description,
		"color":       actions.NormalizeColor(form.Color, "indigo"),
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Campaign updated.")

	return web.RedirectRoute("campaigns.index")
}

func Destroy(r *web.Request) *web.Response {
	campaign, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageCampaign(&campaign)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &campaign); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Campaign deleted. Associated links remain active without a campaign.")

	return web.RedirectRoute("campaigns.index")
}
