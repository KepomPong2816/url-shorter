package jobs

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type RecordClick struct {
	LinkID        int64     `json:"link_id"`
	TargetID      *int64    `json:"target_id"`
	TargetLabel   string    `json:"target_label"`
	Counted       bool      `json:"counted,omitempty"`
	LimitReached  bool      `json:"limit_reached,omitempty"`
	ClickedAt     time.Time `json:"clicked_at"`
	IP            string    `json:"ip"`
	HeaderCountry string    `json:"header_country"`
	HeaderCity    string    `json:"header_city"`
	UserAgent     string    `json:"user_agent"`
	Referer       string    `json:"referer"`
	UTMSource     string    `json:"utm_source"`
	UTMMedium     string    `json:"utm_medium"`
	UTMCampaign   string    `json:"utm_campaign"`
}

func (j RecordClick) Handle(ctx context.Context) error {
	if err := actions.RecordLinkClick(ctx, actions.RecordLinkClickInput{
		LinkID:        j.LinkID,
		TargetID:      j.TargetID,
		TargetLabel:   j.TargetLabel,
		Counted:       j.Counted,
		ClickedAt:     j.ClickedAt,
		IP:            j.IP,
		HeaderCountry: j.HeaderCountry,
		HeaderCity:    j.HeaderCity,
		UserAgent:     j.UserAgent,
		Referer:       j.Referer,
		UTMSource:     j.UTMSource,
		UTMMedium:     j.UTMMedium,
		UTMCampaign:   j.UTMCampaign,
	}); err != nil {
		return err
	}

	link, err := model.Find[models.Link](ctx, j.LinkID)
	if err == nil && link.UserID != nil {
		DispatchWebhooksForUser(ctx, *link.UserID, models.WebhookEventLinkClicked, map[string]any{
			"link_id":      link.ID,
			"slug":         link.Slug,
			"original_url": link.OriginalURL,
			"target_label": j.TargetLabel,
			"click_count":  link.ClickCount,
			"clicked_at":   j.ClickedAt.UTC().Format(time.RFC3339),
		})

		if j.LimitReached && link.MaxClicks != nil && *link.MaxClicks > 0 {
			DispatchWebhooksForUser(ctx, *link.UserID, models.WebhookEventLinkLimitReached, map[string]any{
				"link_id":     link.ID,
				"slug":        link.Slug,
				"max_clicks":  *link.MaxClicks,
				"click_count": link.ClickCount,
			})
		}
	}

	return nil
}
