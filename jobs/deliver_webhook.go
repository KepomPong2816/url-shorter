package jobs

import (
	"context"
	"errors"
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
	delivery, err := actions.DeliverWebhook(ctx, j.WebhookID, j.EventType, j.Data)
	if err != nil {
		slog.DebugContext(ctx, "webhook delivery failed", "webhook_id", j.WebhookID, "event", j.EventType, "error", err)

		// Retry on transient transport failures, rate limits, or 5xx responses,
		// while treating client 4xx errors and SSRF blocks as terminal.
		var statusRetryable bool
		if delivery.StatusCode != nil {
			statusRetryable = *delivery.StatusCode >= 500 || *delivery.StatusCode == 429
		} else if delivery.ID > 0 {
			statusRetryable = true
		}

		if statusRetryable && !errors.Is(err, context.Canceled) {
			return err
		}
	}

	return nil
}

func DispatchWebhooksForUser(ctx context.Context, userID int64, eventType string, data map[string]any) {
	DispatchWebhooksForUserBatch(ctx, userID, eventType, []map[string]any{data})
}

// DispatchWebhooksForUserBatch dispatches an event for multiple payloads using a single webhook query.
func DispatchWebhooksForUserBatch(ctx context.Context, userID int64, eventType string, items []map[string]any) {
	if userID <= 0 || len(items) == 0 {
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
		for _, data := range items {
			if _, dispErr := queue.Dispatch(ctx, DeliverWebhook{
				WebhookID: wh.ID,
				EventType: eventType,
				Data:      data,
			}); dispErr != nil {
				slog.WarnContext(ctx, "failed to dispatch webhook job", "webhook_id", wh.ID, "event", eventType, "error", dispErr)
			}
		}
	}
}
