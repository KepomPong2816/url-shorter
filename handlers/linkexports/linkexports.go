package linkexports

import (
	"fmt"
	"io"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ExportQuery struct {
	Range       string `json:"range"`
	From        string `json:"from"`
	To          string `json:"to"`
	ExcludeBots string `json:"exclude_bots"`
}

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewLink(&link)); err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[ExportQuery]()
	if err != nil {
		return web.Fail(err)
	}

	filter := actions.ParseAnalyticsFilter(query.Range, query.From, query.To, query.ExcludeBots)
	filename := fmt.Sprintf("analytics-%s-%s.csv", link.Slug, date.Now(r).Format("20060102"))

	return web.Stream(func(w io.Writer) error {
		return actions.WriteLinkClicksCSV(r, w, link.ID, filter)
	}).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
}
