package models

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
)

const (
	WebhookEventLinkCreated      = "link.created"
	WebhookEventLinkClicked      = "link.clicked"
	WebhookEventLinkLimitReached = "link.limit_reached"
	WebhookEventTest             = "webhook.test"
)

type Webhook struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	Name            string     `json:"name"`
	URL             string     `json:"url"`
	Secret          string     `json:"-"`
	Events          string     `json:"events"`
	IsActive        bool       `json:"is_active" db:",default"`
	LastStatusCode  *int       `json:"last_status_code"`
	LastDeliveredAt *time.Time `json:"last_delivered_at"`
	LastError       *string    `json:"last_error"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	User       *User             `json:"user,omitzero" model:"belongs_to"`
	Deliveries []WebhookDelivery `json:"deliveries,omitzero" model:"has_many"`
}

type WebhookDelivery struct {
	ID              int64     `json:"id"`
	WebhookID       int64     `json:"webhook_id"`
	EventType       string    `json:"event_type"`
	Payload         string    `json:"payload"`
	StatusCode      *int      `json:"status_code"`
	ResponseExcerpt *string   `json:"response_excerpt"`
	DurationMs      int       `json:"duration_ms" db:",default"`
	Succeeded       bool      `json:"succeeded" db:",default"`
	ErrorMessage    *string   `json:"error_message"`
	DeliveredAt     time.Time `json:"delivered_at"`

	Webhook *Webhook `json:"webhook,omitzero" model:"belongs_to"`
}

func (w Webhook) SecretPreview() string {
	if len(w.Secret) <= 10 {
		return "••••••••"
	}
	return w.Secret[:10] + "••••••••"
}

func (w Webhook) SubscribedEvents() []string {
	parts := strings.Split(w.Events, ",")
	events := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.ToLower(strings.TrimSpace(part))
		if trimmed != "" {
			events = append(events, trimmed)
		}
	}
	return events
}

func (w Webhook) SubscribesTo(event string) bool {
	if event == WebhookEventTest {
		return true
	}
	return slices.Contains(w.SubscribedEvents(), strings.ToLower(strings.TrimSpace(event)))
}

func ManageWebhook(webhook *Webhook) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user == nil || webhook.UserID != user.ID {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}
