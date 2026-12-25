package actions

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/rules"
)

var ValidWebhookEvents = []string{
	models.WebhookEventLinkCreated,
	models.WebhookEventLinkClicked,
	models.WebhookEventLinkLimitReached,
}

func NormalizeWebhookEvents(events []string) []string {
	seen := make(map[string]struct{}, len(events))
	out := make([]string, 0, len(events))
	for _, raw := range events {
		for _, part := range strings.Split(raw, ",") {
			ev := strings.ToLower(strings.TrimSpace(part))
			if ev == "" || !slices.Contains(ValidWebhookEvents, ev) {
				continue
			}
			if _, exists := seen[ev]; exists {
				continue
			}
			seen[ev] = struct{}{}
			out = append(out, ev)
		}
	}
	return out
}

func GenerateWebhookSecret() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate webhook secret: %w", err)
	}
	return "whsec_" + hex.EncodeToString(buf), nil
}

func SignWebhookPayload(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func DeliverWebhook(ctx context.Context, webhookID int64, eventType string, data map[string]any) (models.WebhookDelivery, error) {
	webhook, err := model.Find[models.Webhook](ctx, webhookID)
	if err != nil {
		if db.IsNotFound(err) {
			return models.WebhookDelivery{}, nil
		}
		return models.WebhookDelivery{}, err
	}

	if !webhook.IsActive && eventType != models.WebhookEventTest {
		return models.WebhookDelivery{}, nil
	}

	if err := rules.CheckURLSafety(ctx, webhook.URL); err != nil {
		return models.WebhookDelivery{}, err
	}

	now := date.Now(ctx).UTC()
	envelope := map[string]any{
		"event":     eventType,
		"timestamp": now.Format(time.RFC3339),
		"data":      data,
	}
	payloadBytes, err := json.Marshal(envelope)
	if err != nil {
		return models.WebhookDelivery{}, fmt.Errorf("marshal webhook payload: %w", err)
	}

	ts := strconv.FormatInt(now.Unix(), 10)
	sig := SignWebhookPayload(webhook.Secret, ts, payloadBytes)

	started := time.Now()
	res, reqErr := httpclient.Timeout(5*time.Second).
		Transport(rules.SafeHTTPTransport(ctx)).
		CheckRedirect(rules.SafeRedirectPolicy(ctx, 0)).
		Retry(2, 100*time.Millisecond).
		Header("User-Agent", "Shortify-Webhooks/1.0").
		Header("X-Shortify-Event", eventType).
		Header("X-Shortify-Timestamp", ts).
		Header("X-Shortify-Signature", sig).
		Body(payloadBytes, "application/json").
		Post(ctx, webhook.URL)
	durationMs := int(time.Since(started).Milliseconds())

	var statusCode *int
	var excerpt *string
	var errMsg *string
	succeeded := false

	if res != nil {
		code := res.Status
		statusCode = &code
		if text := strings.TrimSpace(res.Text()); text != "" {
			if len(text) > 500 {
				text = text[:500]
			}
			excerpt = &text
		}
		if reqErr == nil && res.Successful() {
			succeeded = true
		}
	}

	if !succeeded {
		msg := ""
		if reqErr != nil {
			msg = reqErr.Error()
		} else if statusCode != nil {
			msg = fmt.Sprintf("HTTP %d", *statusCode)
		} else {
			msg = "Webhook delivery failed."
		}
		if len(msg) > 255 {
			msg = msg[:255]
		}
		errMsg = &msg
	}

	delivery := models.WebhookDelivery{
		WebhookID:       webhook.ID,
		EventType:       eventType,
		Payload:         string(payloadBytes),
		StatusCode:      statusCode,
		ResponseExcerpt: excerpt,
		DurationMs:      durationMs,
		Succeeded:       succeeded,
		ErrorMessage:    errMsg,
		DeliveredAt:     now,
	}
	if createErr := model.Create(ctx, &delivery); createErr != nil {
		return delivery, createErr
	}

	_ = model.Update(ctx, &webhook, db.Values{
		"last_status_code":  statusCode,
		"last_delivered_at": now,
		"last_error":        errMsg,
	})

	return delivery, reqErr
}
