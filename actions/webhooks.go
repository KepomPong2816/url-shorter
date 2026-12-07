package actions

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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
		Retry(2, 100*time.Millisecond).
		Transport(rules.NewSafeHTTPTransport(ctx)).
		CheckRedirect(rules.SafeRedirectPolicy(ctx, 0)).
		Header("User-Agent", "Shortify-Webhooks/1.0").
		Header("X-Shortify-Event", eventType).
		Header("X-Shortify-Timestamp", ts).
		Header("X-Shortify-Signature", sig).
		Body(payloadBytes, "application/json").
		Stream(ctx, http.MethodPost, webhook.URL)
	durationMs := int(time.Since(started).Milliseconds())

	var statusCode *int
	var excerpt *string
	var errMsg *string
	succeeded := false

	if res != nil {
		defer res.Body.Close()

		code := res.StatusCode
		statusCode = &code

		if bodyBytes, readErr := io.ReadAll(io.LimitReader(res.Body, 16*1024)); readErr == nil {
			if text := strings.TrimSpace(string(bodyBytes)); text != "" {
				truncated := TruncateRunes(text, 300)
				excerpt = &truncated
			}
		}

		if reqErr == nil && res.StatusCode >= 200 && res.StatusCode < 300 {
			succeeded = true
		}
	}

	var deliveryErr error
	if !succeeded {
		msg := ""
		if reqErr != nil {
			deliveryErr = reqErr
			msg = reqErr.Error()
		} else if statusCode != nil {
			deliveryErr = fmt.Errorf("webhook returned HTTP %d", *statusCode)
			msg = fmt.Sprintf("HTTP %d", *statusCode)
		} else {
			deliveryErr = errors.New("webhook delivery failed")
			msg = "Webhook delivery failed."
		}
		msg = TruncateRunes(msg, 255)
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

	return delivery, deliveryErr
}
