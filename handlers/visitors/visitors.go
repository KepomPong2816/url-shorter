package visitors

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type VisitorsQuery struct {
	Range       string `json:"range"`
	IncludeBots bool   `json:"include_bots"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewVisitors); err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[VisitorsQuery]()
	if err != nil {
		return web.Fail(err)
	}

	report, err := actions.GetWebsiteVisitReport(r, actions.VisitReportFilter{
		Range:       query.Range,
		IncludeBots: query.IncludeBots,
	})
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Visitors/Index", inertia.Props{
		"report": report,
	})
}
