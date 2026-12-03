package webhooktests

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
	webhook, err := model.FromRoute[models.Webhook](r, "webhook")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageWebhook(&webhook)); err != nil {
		return web.Fail(err)
	}

	delivery, _ := actions.DeliverWebhook(r, webhook.ID, models.WebhookEventTest, map[string]any{
		"webhook_id": webhook.ID,
		"name":       webhook.Name,
		"message":    "Test delivery from Shortify",
	})

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{
			"data": delivery,
		})
	}

	if delivery.Succeeded {
		inertia.Flash(r, "toast", "Test webhook delivered successfully.")
	} else {
		inertia.Flash(r, "toast", "Test webhook failed — check delivery logs.")
	}

	return web.Back()
}
