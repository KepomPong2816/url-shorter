package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDailyStatsAggregationCommandIsIdempotentAndExposedInAPI(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	_, apiToken, err := actions.CreateAPIToken(client.Context(), owner.ID, "Daily Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "daily-agg"
	})

	now := date.Now(client.Context()).UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	yesterday := today.AddDate(0, 0, -1)

	// Day 1 (today): 2 human clicks (2 unique IPs) + 1 bot click
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = today
		c.IPHash = "ip-a"
		c.IsBot = false
	})
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = today.Add(5 * time.Minute)
		c.IPHash = "ip-b"
		c.IsBot = false
	})
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = today.Add(10 * time.Minute)
		c.IPHash = "bot-1"
		c.IsBot = true
	})

	// Day 2 (yesterday): 2 human clicks from same IP
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = yesterday
		c.IPHash = "ip-a"
		c.IsBot = false
	})
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = yesterday.Add(2 * time.Minute)
		c.IPHash = "ip-a"
		c.IsBot = false
	})

	// Run aggregation twice to verify idempotency
	firstCount, err := actions.AggregateDailyStats(client.Context(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if firstCount != 2 {
		t.Fatalf("expected 2 daily buckets upserted, got %d", firstCount)
	}

	secondCount, err := actions.AggregateDailyStats(client.Context(), 7)
	if err != nil {
		t.Fatal(err)
	}
	if secondCount != 2 {
		t.Fatalf("expected 2 daily buckets updated on rerun, got %d", secondCount)
	}

	client.AssertDatabaseCount("link_daily_stats", 2)

	stats, err := actions.GetLinkDailyStats(client.Context(), link.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats) != 2 {
		t.Fatalf("expected 2 daily stat rows, got %d", len(stats))
	}

	// Ordered descending by stat_date: index 0 is today, index 1 is yesterday
	if stats[0].TotalClicks != 3 || stats[0].HumanClicks != 2 || stats[0].BotClicks != 1 || stats[0].UniqueVisitors != 2 {
		t.Fatalf("unexpected today daily stats: %+v", stats[0])
	}
	if stats[1].TotalClicks != 2 || stats[1].HumanClicks != 2 || stats[1].BotClicks != 0 || stats[1].UniqueVisitors != 1 {
		t.Fatalf("unexpected yesterday daily stats: %+v", stats[1])
	}

	client.WithHeader("Authorization", "Bearer "+apiToken).
		Get(fmt.Sprintf("/api/v1/links/%d/stats", link.ID)).
		AssertOK().
		AssertJSONCount("data.daily_stats", 2)
}

func TestWebhooksDeliverSignedHMACPayloadsOnLinkLifecycleAndEnforceSSRF(t *testing.T) {
	client := tests.New(t)
	httpFake := httpclienttest.New(client).
		Respond("hooks.example.com/*", httpclienttest.Text(`{"ok":true}`))

	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	_, ownerToken, err := actions.CreateAPIToken(client.Context(), owner.ID, "Hook Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Reject internal SSRF webhook URL
	client.ActingAs(&owner).From("/settings/webhooks").Post("/settings/webhooks", url.Values{
		"name":     {"Local SSRF"},
		"url":      {"http://127.0.0.1/hook"},
		"events[]": {models.WebhookEventLinkCreated},
	}).AssertRedirect("/settings/webhooks").AssertInvalid("url")

	// Create active webhook subscribed to all lifecycle events
	client.ActingAs(&owner).From("/settings/webhooks").Post("/settings/webhooks", url.Values{
		"name":     {"Production Hook"},
		"url":      {"https://hooks.example.com/events"},
		"events[]": {models.WebhookEventLinkCreated, models.WebhookEventLinkClicked, models.WebhookEventLinkLimitReached},
	}).AssertRedirect("/settings/webhooks").AssertValid()

	webhook, err := model.Query[models.Webhook]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// 1. Creating a link with max_clicks=1 fires link.created
	client.ActingAs(&owner).From("/links").Post("/links", url.Values{
		"original_url": {"https://example.com/hook-target"},
		"slug":         {"hook-one"},
		"max_clicks":   {"1"},
	}).AssertRedirect("/links").AssertValid()

	httpFake.AssertSentCount(1)

	// 2. Clicking the link fires BOTH link.clicked AND link.limit_reached
	client.WithoutRedirects().Get("/hook-one").AssertFound()
	httpFake.AssertSentCount(3)

	// 3. Manual test delivery via web and API v1
	client.ActingAs(&owner).
		From("/settings/webhooks").
		Post(fmt.Sprintf("/settings/webhooks/%d/test", webhook.ID), nil).
		AssertRedirect("/settings/webhooks")

	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON(fmt.Sprintf("/api/v1/webhooks/%d/test", webhook.ID), map[string]any{}).
		AssertOK().
		AssertJSONPath("data.succeeded", true).
		AssertJSONPath("data.status_code", 200)

	httpFake.AssertSentCount(5)
	client.AssertDatabaseCount("webhook_deliveries", 5)

	// Verify HMAC-SHA256 signatures and headers on all 5 recorded deliveries
	seenEvents := make(map[string]bool)
	for _, rec := range httpFake.Recorded() {
		req := rec.Request
		ev := req.Header.Get("X-Shortify-Event")
		ts := req.Header.Get("X-Shortify-Timestamp")
		sig := req.Header.Get("X-Shortify-Signature")
		if ev == "" || ts == "" || sig == "" {
			t.Fatalf("missing webhook signature headers on %s", req.URL)
		}
		expectedSig := actions.SignWebhookPayload(webhook.Secret, ts, req.Body)
		if sig != expectedSig {
			t.Fatalf("invalid signature for %s: got %q, want %q", ev, sig, expectedSig)
		}
		seenEvents[ev] = true
	}

	for _, expectedEvent := range []string{
		models.WebhookEventLinkCreated,
		models.WebhookEventLinkClicked,
		models.WebhookEventLinkLimitReached,
		models.WebhookEventTest,
	} {
		if !seenEvents[expectedEvent] {
			t.Fatalf("expected webhook event %q to be delivered", expectedEvent)
		}
	}

	// Tenant isolation
	client.ActingAs(&other).Patch(fmt.Sprintf("/settings/webhooks/%d", webhook.ID), url.Values{
		"name": {"Hijacked"},
	}).AssertNotFound()
	client.ActingAs(&other).Post(fmt.Sprintf("/settings/webhooks/%d/test", webhook.ID), nil).AssertNotFound()
	client.ActingAs(&other).Delete(fmt.Sprintf("/settings/webhooks/%d", webhook.ID)).AssertNotFound()
}
