package bulklinks

import (
	"fmt"
	"io"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type BulkImportForm struct {
	File       *web.Upload `json:"file"`
	CSVText    string      `json:"csv_text"`
	CampaignID *int64      `json:"campaign_id"`
	Tags       string      `json:"tags"`
}

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	campaigns, err := model.Query[models.Campaign]().
		WhereEq("user_id", user.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tags, err := model.Query[models.Tag]().
		WhereEq("user_id", user.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Links/BulkImport", inertia.Props{
		"campaigns": campaigns,
		"tags":      tags,
	})
}

func Store(r *web.Request) *web.Response {
	var form BulkImportForm
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	campaignID, err := actions.VerifyUserCampaignID(r, user.ID, form.CampaignID)
	if err != nil {
		return web.Fail(err)
	}

	var reader io.Reader
	if form.File != nil {
		if form.File.Size > 2*1024*1024 {
			return web.Invalid("file", "CSV file must not exceed 2 MB.")
		}
		uploaded, openErr := form.File.Open()
		if openErr != nil {
			return web.Fail(openErr)
		}
		defer uploaded.Close()
		reader = uploaded
	} else if strings.TrimSpace(form.CSVText) != "" {
		reader = strings.NewReader(form.CSVText)
	} else {
		return web.Invalid("file", "Please upload a CSV file or paste URLs / CSV rows.")
	}

	summary, err := actions.BulkImportLinksCSV(
		r,
		user.ID,
		reader,
		campaignID,
		actions.SplitTagNames(form.Tags),
		200,
	)
	if err != nil {
		return web.Invalid("file", err.Error())
	}

	webhookPayloads := make([]map[string]any, 0, len(summary.CreatedLinks))
	for _, created := range summary.CreatedLinks {
		jobs.DispatchMetadataFetchIfNeeded(r, created)
		view := actions.BuildLinkView(r, created, true)
		webhookPayloads = append(webhookPayloads, map[string]any{
			"link_id":      view.ID,
			"slug":         view.Slug,
			"short_url":    view.ShortURL,
			"original_url": view.OriginalURL,
			"max_clicks":   view.MaxClicks,
		})
	}
	jobs.DispatchWebhooksForUserBatch(r, user.ID, models.WebhookEventLinkCreated, webhookPayloads)

	inertia.Flash(r, "bulkSummary", summary)
	inertia.Flash(r, "toast", fmt.Sprintf("Bulk import finished: %d created, %d skipped.", summary.CreatedCount, summary.FailedCount))

	return web.RedirectRoute("links.bulk")
}

func Template(r *web.Request) *web.Response {
	content := actions.BuildBulkCSVTemplate()

	return web.Attachment("bulk-shorten-template.csv", strings.NewReader(content)).
		WithHeader("Content-Type", "text/csv; charset=utf-8")
}
