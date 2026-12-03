package apilinkstats

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StatsQuery struct {
	Range       string `json:"range"`
	From        string `json:"from"`
	To          string `json:"to"`
	ExcludeBots string `json:"exclude_bots"`
}

type LinkSummary struct {
	ID       int64  `json:"id"`
	Slug     string `json:"slug"`
	ShortURL string `json:"short_url"`
}

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewLink(&link)); err != nil {
		return web.Fail(err)
	}

	_ = model.Load(r, &link, "custom_domain")

	query, err := r.Query[StatsQuery]()
	if err != nil {
		return web.Fail(err)
	}

	filter := actions.ParseAnalyticsFilter(query.Range, query.From, query.To, query.ExcludeBots)
	report, err := actions.GetLinkAnalytics(r, link.ID, filter)
	if err != nil {
		return web.Fail(err)
	}

	dailyStats, err := actions.GetLinkDailyStats(r, link.ID, 30)
	if err != nil {
		return web.Fail(err)
	}

	view := actions.BuildLinkView(r, link, true)

	return web.JSON(map[string]any{
		"data": map[string]any{
			"link": LinkSummary{
				ID:       view.ID,
				Slug:     view.Slug,
				ShortURL: view.ShortURL,
			},
			"filters":           report.Filters,
			"summary":           report.Summary,
			"timeline":          report.Timeline,
			"daily_stats":       dailyStats,
			"countries":         report.Countries,
			"cities":            report.Cities,
			"targets":           report.Targets,
			"devices":           report.Devices,
			"browsers":          report.Browsers,
			"operating_systems": report.OperatingSystems,
			"traffic_sources":   report.TrafficSources,
			"top_referrers":     report.TopReferrers,
			"utm_campaigns":     report.UTMCampaigns,
		},
	})
}
