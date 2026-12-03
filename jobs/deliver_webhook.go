package jobs

import (
	"context"
	"log/slog"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type DeliverWebhook struct {
	WebhookID int64          `json:"webhook_id"`
	EventType string         `json:"event_type"`
	Data      map[string]any `json:"data"`
}

func (j DeliverWebhook) Handle(ctx context.Context) error {
	if _, err := actions.DeliverWebhook(ctx, j.WebhookID, j.EventType, j.Data); err != nil {
		slog.DebugContext(ctx, "webhook delivery failed", "webhook_id", j.WebhookID, "event", j.EventType, "error", err)
	}

	return nil
}

func DispatchWebhooksForUser(ctx context.Context, userID int64, eventType string, data map[string]any) {
	if userID <= 0 {
		return
	}

	webhooks, err := model.Query[models.Webhook]().
		WhereEq("user_id", userID).
		WhereEq("is_active", true).
		Get(ctx)
	if err != nil {
		slog.DebugContext(ctx, "failed to load active webhooks", "user_id", userID, "error", err)
		return
	}

	for _, wh := range webhooks {
		if !wh.SubscribesTo(eventType) {
			continue
		}
		_, _ = queue.Dispatch(ctx, DeliverWebhook{
			WebhookID: wh.ID,
			EventType: eventType,
			Data:      data,
		})
	}
}
