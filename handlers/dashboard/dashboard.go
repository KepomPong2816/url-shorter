package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Summary struct {
	TotalLinks     int   `json:"totalLinks"`
	ActiveLinks    int   `json:"activeLinks"`
	TotalClicks    int64 `json:"totalClicks"`
	Clicks7d       int64 `json:"clicks7d"`
	ProtectedLinks int   `json:"protectedLinks"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	now := date.Now(r)

	base := db.Table("links").WhereEq("user_id", user.ID)

	totalLinks, err := base.Count(r)
	if err != nil {
		return web.Fail(err)
	}

	activeLinks, err := base.
		WhereEq("is_active", true).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("expires_at").OrWhereGt("expires_at", now)
		}).
		WhereRaw("(max_clicks is null or click_count < max_clicks)").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	totalClicks, err := base.Sum[int64](r, "click_count")
	if err != nil {
		return web.Fail(err)
	}

	protectedLinks, err := base.WhereNotNull("password_hash").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	topLinks, err := model.Query[models.Link]().
		WhereEq("user_id", user.ID).
		With("custom_domain").
		OrderByDesc("click_count").
		Latest("created_at").
		Latest("id").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recentLinks, err := model.Query[models.Link]().
		WhereEq("user_id", user.ID).
		With("custom_domain").
		Latest("created_at").
		Latest("id").
		Limit(5).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var visitOverview *actions.WebsiteVisitOverview
	if user.IsAdmin {
		overview, overviewErr := actions.GetWebsiteVisitOverview(r)
		if overviewErr != nil {
			return web.Fail(overviewErr)
		}
		visitOverview = &overview
	}

	clicks7d, clickTrend, err := actions.GetUserClickTrend(r, user.ID, 7)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Index", inertia.Props{
		"summary": Summary{
			TotalLinks:     totalLinks,
			ActiveLinks:    activeLinks,
			TotalClicks:    totalClicks,
			Clicks7d:       clicks7d,
			ProtectedLinks: protectedLinks,
		},
		"topLinks":      actions.BuildLinkViews(r, topLinks, true),
		"recentLinks":   actions.BuildLinkViews(r, recentLinks, true),
		"visitOverview": visitOverview,
		"clickTrend":    clickTrend,
	})
}
