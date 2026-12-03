package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestRedirectDispatchesRecordClickJob(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	user := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "async-click"
		l.OriginalURL = "https://example.com/product?utm_source=ig&utm_medium=story"
	})

	client.WithHeader("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1").
		WithHeader("Referer", "https://l.instagram.com/").
		WithHeader("CF-IPCountry", "ID").
		WithHeader("CF-IPCity", "Jakarta%20Selatan").
		WithoutRedirects().
		Get("/async-click?utm_campaign=ramadan").
		AssertFound()

	queued.AssertPushed(func(job queuetest.Job[jobs.RecordClick]) bool {
		return job.Job.LinkID == link.ID &&
			job.Job.HeaderCountry == "ID" &&
			job.Job.HeaderCity == "Jakarta Selatan" &&
			job.Job.UTMSource == "ig" &&
			job.Job.UTMMedium == "story" &&
			job.Job.UTMCampaign == "ramadan"
	})
}

func TestRecordClickJobParsesMetadataAndUpdatesClickCount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "job-parse"
		l.OriginalURL = "https://example.com/landing"
	})

	now := date.Now(client.Context())

	// Mobile + social referer
	client.Attempt(jobs.RecordClick{
		LinkID:    link.ID,
		ClickedAt: now,
		IP:        "203.0.113.10",
		UserAgent: "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 Chrome/128.0.0.0 Mobile Safari/537.36",
		Referer:   "https://t.co/abc123",
	}).AssertSucceeded()

	// Bot request
	client.Attempt(jobs.RecordClick{
		LinkID:    link.ID,
		ClickedAt: now,
		IP:        "203.0.113.11",
		UserAgent: "Googlebot/2.1 (+http://www.google.com/bot.html)",
	}).AssertSucceeded()

	// UTM desktop request
	client.Attempt(jobs.RecordClick{
		LinkID:      link.ID,
		ClickedAt:   now,
		IP:          "203.0.113.10",
		UserAgent:   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/128.0.0.0 Safari/537.36",
		UTMSource:   "newsletter",
		UTMMedium:   "email",
		UTMCampaign: "launch",
	}).AssertSucceeded()

	clicks, err := model.Query[models.LinkClick]().WhereEq("link_id", link.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(clicks) != 3 {
		t.Fatalf("recorded %d clicks, want 3", len(clicks))
	}

	if clicks[0].DeviceType != models.DeviceMobile || clicks[0].TrafficSource != models.SourceSocial {
		t.Fatalf("unexpected first click classification: %+v", clicks[0])
	}
	if !clicks[1].IsBot || clicks[1].DeviceType != models.DeviceBot {
		t.Fatalf("expected second click to be classified as bot: %+v", clicks[1])
	}
	if clicks[2].TrafficSource != models.SourceUTM || clicks[2].DeviceType != models.DeviceDesktop {
		t.Fatalf("unexpected third click classification: %+v", clicks[2])
	}

	freshLink, err := model.Find[models.Link](client.Context(), link.ID)
	if err != nil {
		t.Fatal(err)
	}
	if freshLink.ClickCount != 3 || freshLink.LastClickedAt == nil {
		t.Fatalf("expected click_count=3 and populated last_clicked_at, got %+v", freshLink)
	}
}

func TestRecordClickJobResolvesAndCachesPublicIPGeoLocation(t *testing.T) {
	client := tests.New(t)
	httpFake := httpclienttest.New(client).Respond(
		"ipwho.is/*",
		httpclienttest.JSON(map[string]any{
			"success":      true,
			"country_code": "SG",
			"country":      "Singapore",
			"city":         "Singapore",
		}),
	)

	user := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "geo-click"
	})

	now := date.Now(client.Context())
	client.Attempt(jobs.RecordClick{
		LinkID:    link.ID,
		ClickedAt: now,
		IP:        "103.10.66.1",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0",
	}).AssertSucceeded()

	// Second click with same IP uses cached geolocation
	client.Attempt(jobs.RecordClick{
		LinkID:    link.ID,
		ClickedAt: now,
		IP:        "103.10.66.1",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0",
	}).AssertSucceeded()

	httpFake.AssertSentCount(1)

	clicks, err := model.Query[models.LinkClick]().WhereEq("link_id", link.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(clicks) != 2 {
		t.Fatalf("got %d clicks, want 2", len(clicks))
	}
	if clicks[0].CountryCode != "SG" || clicks[0].CountryName != "Singapore" || clicks[0].City == nil || *clicks[0].City != "Singapore" {
		t.Fatalf("unexpected resolved geolocation: %+v", clicks[0])
	}

	_ = actions.GeoLocation{}
}
