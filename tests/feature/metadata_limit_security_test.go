package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/rules"
	"app/tests"
)

func TestAdvancedURLSafetyRejectsPrivateIPsCredentialsAndBlockedDomains(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BLOCKED_URL_DOMAINS": "phish-bad.example",
	}))

	owner := client.Create(factories.User)
	_, apiToken, err := actions.CreateAPIToken(client.Context(), owner.ID, "Security Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	unsafeURLs := []string{
		"http://127.0.0.1/secret",
		"http://169.254.169.254/latest/meta-data/",
		"http://192.168.1.1/admin",
		"http://10.0.0.5/internal",
		"http://[::1]/loopback",
		"http://2130706433/",
		"http://0x7f000001/",
		"http://intranet/admin",
		"http://service.internal/api",
		"http://app.localhost/login",
		"https://google.com@evil.example.com/login",
		"https://malware.testing.google.test/page",
		"https://sub.phish-bad.example/path",
	}

	for i, badURL := range unsafeURLs {
		if err := rules.CheckURLSafety(client.Context(), badURL); err == nil {
			t.Fatalf("expected CheckURLSafety to reject %q", badURL)
		}

		if i < 4 {
			client.From("/").Post("/shorten", url.Values{
				"original_url": {badURL},
			}).AssertRedirect("/").AssertInvalid("original_url")
		}

		client.ActingAs(&owner).From("/links").Post("/links", url.Values{
			"original_url": {badURL},
		}).AssertRedirect("/links").AssertInvalid("original_url")

		client.WithHeader("Authorization", "Bearer "+apiToken).
			PostJSON("/api/v1/links", map[string]any{
				"original_url": badURL,
			}).
			AssertStatus(http.StatusUnprocessableEntity)
	}

	client.ActingAs(&owner).From("/links").Post("/links", url.Values{
		"original_url": {"https://example.com/safe"},
		"slug":         {"safe-public-link"},
	}).AssertRedirect("/links").AssertValid()

	client.AssertDatabaseHas("links", db.Values{
		"slug":         "safe-public-link",
		"original_url": "https://example.com/safe",
	})
}

func TestMaxClickLimitEnforcesQuotaAcrossRedirectUnlockAndAPI(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	_, apiToken, err := actions.CreateAPIToken(client.Context(), owner.ID, "Quota Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From("/links").Post("/links", url.Values{
		"original_url": {"https://example.com/limited-offer"},
		"slug":         {"quota-two"},
		"max_clicks":   {"2"},
	}).AssertRedirect("/links").AssertValid()

	link, err := model.Query[models.Link]().WhereEq("slug", "quota-two").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if link.MaxClicks == nil || *link.MaxClicks != 2 {
		t.Fatalf("expected max_clicks=2, got %v", link.MaxClicks)
	}

	// Click 1 & 2 succeed
	client.WithoutRedirects().Get("/quota-two").AssertFound()
	client.WithoutRedirects().Get("/quota-two").AssertFound()

	// Click 3 is rejected with 410 Gone (limit_reached)
	client.WithoutRedirects().
		Get("/quota-two").
		AssertStatus(http.StatusGone).
		AssertInertia("Links/Inactive").
		AssertProp("slug", "quota-two").
		AssertProp("reason", "limit_reached")

	// Status filters distinguish exhausted links from active ones
	client.ActingAs(&owner).
		Get("/links?status=limit_reached").
		AssertOK().
		AssertInertia("Links/Index").
		AssertProp("links.total", 1)

	client.ActingAs(&owner).
		Get("/links?status=active").
		AssertOK().
		AssertInertia("Links/Index").
		AssertProp("links.total", 0)

	// Password-protected link at its click limit also returns 410 on /unlock/{code}
	hashed, err := hash.Make(client.Context(), "secret123")
	if err != nil {
		t.Fatal(err)
	}
	limitOne := int64(1)
	client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "pw-limited"
		l.PasswordHash = &hashed
		l.MaxClicks = &limitOne
		l.ClickCount = 1
	})

	client.Get("/unlock/pw-limited").
		AssertStatus(http.StatusGone).
		AssertInertia("Links/Inactive").
		AssertProp("reason", "limit_reached")

	// Increasing or clearing max_clicks via API restores redirectability
	client.WithHeader("Authorization", "Bearer "+apiToken).
		PatchJSON(fmt.Sprintf("/api/v1/links/%d", link.ID), map[string]any{
			"max_clicks": 5,
		}).
		AssertOK().
		AssertJSONPath("data.max_clicks", 5).
		AssertJSONPath("data.is_click_limit_reached", false)

	client.WithoutRedirects().Get("/quota-two").AssertFound()

	client.WithHeader("Authorization", "Bearer "+apiToken).
		PatchJSON(fmt.Sprintf("/api/v1/links/%d", link.ID), map[string]any{
			"max_clicks": nil,
		}).
		AssertOK().
		AssertJSONPath("data.max_clicks", nil).
		AssertJSONPath("data.is_click_limit_reached", false)

	client.WithoutRedirects().Get("/quota-two").AssertFound()
}

func TestAutoFetchMetadataJobAndManualRefreshEndpoint(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"AUTO_FETCH_METADATA": "true",
	}))

	httpFake := httpclienttest.New(client).
		Respond(
			"example.com/article",
			httpclienttest.Text("<!doctype html><html><head><title>  Launch &amp; Announcement  </title></head><body>Hi</body></html>").
				WithHeader("Content-Type", "text/html; charset=utf-8"),
		).
		Respond(
			"example.com/og-only",
			httpclienttest.Text(`<!doctype html><html><head><meta property="og:title" content="OpenGraph Title"></head><body>Hi</body></html>`).
				WithHeader("Content-Type", "text/html"),
		)

	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	_, ownerToken, err := actions.CreateAPIToken(client.Context(), owner.ID, "Meta Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Blank title auto-fetches <title> on link creation
	client.ActingAs(&owner).From("/links").Post("/links", url.Values{
		"original_url": {"https://example.com/article"},
		"slug":         {"auto-article"},
	}).AssertRedirect("/links").AssertValid()

	client.AssertDatabaseHas("links", db.Values{
		"slug":  "auto-article",
		"title": "Launch & Announcement",
	})
	httpFake.AssertSentCount(1)

	// Explicit title skips auto-fetch
	client.ActingAs(&owner).From("/links").Post("/links", url.Values{
		"original_url": {"https://example.com/article"},
		"slug":         {"manual-title"},
		"title":        {"Manual Title"},
	}).AssertRedirect("/links").AssertValid()

	client.AssertDatabaseHas("links", db.Values{
		"slug":  "manual-title",
		"title": "Manual Title",
	})
	httpFake.AssertSentCount(1)

	// Update URL to og-only and refresh manually via web & API with tenant isolation
	link, err := model.Query[models.Link]().WhereEq("slug", "auto-article").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &link, db.Values{"original_url": "https://example.com/og-only"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&other).Post(fmt.Sprintf("/links/%d/metadata", link.ID), nil).AssertNotFound()

	client.ActingAs(&owner).
		From(fmt.Sprintf("/links/%d", link.ID)).
		Post(fmt.Sprintf("/links/%d/metadata", link.ID), nil).
		AssertRedirect(fmt.Sprintf("/links/%d", link.ID))

	client.AssertDatabaseHas("links", db.Values{
		"id":    link.ID,
		"title": "OpenGraph Title",
	})
	httpFake.AssertSentCount(2)

	// API v1 manual metadata refresh endpoint returns JSON title
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON(fmt.Sprintf("/api/v1/links/%d/metadata", link.ID), map[string]any{}).
		AssertOK().
		AssertJSONPath("data.title", "OpenGraph Title").
		AssertJSONPath("data.fetched", true)

	httpFake.AssertSentCount(3)

	// SSRF guard in FetchURLTitle rejects private IP before sending any HTTP request
	if _, ssrfErr := actions.FetchURLTitle(client.Context(), "http://127.0.0.1/secret"); ssrfErr == nil {
		t.Fatal("expected FetchURLTitle to reject private IP address")
	}
	httpFake.AssertSentCount(3)
}
