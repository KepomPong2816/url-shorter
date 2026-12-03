package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWebsiteVisitsLogCountryAndSkipIgnoredPaths(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "qr-skip"
	})

	client.WithHeader("CF-IPCountry", "ID").
		WithHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0").
		WithHeader("Referer", "https://google.com/search?q=shortify").
		Get("/").
		AssertOK()

	client.AssertDatabaseHas("website_visits", db.Values{
		"path":         "/",
		"country_code": "ID",
		"country_name": "Indonesia",
		"device_type":  "desktop",
		"browser":      "Chrome",
		"os":           "Windows",
		"referer_host": "google.com",
		"is_bot":       false,
	})

	client.Get("/qr/" + link.Slug).AssertOK()
	client.Get("/halaman-tidak-ada").AssertNotFound()

	client.AssertDatabaseCount("website_visits", 1)
}

func TestLocalhostVisitorIsLoggedAsLocalWithoutExternalCall(t *testing.T) {
	client := tests.New(t)
	httpFake := httpclienttest.New(client)

	client.Get("/").AssertOK()

	httpFake.AssertNothingSent()
	client.AssertDatabaseHas("website_visits", db.Values{
		"path":         "/",
		"country_code": "LOCAL",
		"country_name": "Localhost / Local Network",
	})
}

func TestPublicIPLookupResolvesAndCachesCountry(t *testing.T) {
	client := tests.New(t)
	httpFake := httpclienttest.New(client).Respond(
		"api.country.is/*",
		httpclienttest.JSON(map[string]string{
			"ip":      "103.10.66.1",
			"country": "SG",
		}),
	)

	first := actions.ResolveCountry(client.Context(), "103.10.66.1", "")
	if first.Code != "SG" || first.Name != "Singapore" {
		t.Fatalf("expected SG/Singapore, got %+v", first)
	}

	second := actions.ResolveCountry(client.Context(), "103.10.66.1", "")
	if second.Code != "SG" || second.Name != "Singapore" {
		t.Fatalf("expected cached SG/Singapore, got %+v", second)
	}

	httpFake.AssertSentCount(1)
}

func TestVisitorsDashboardRequiresAuthAndShowsCountryBreakdown(t *testing.T) {
	guestClient := tests.New(t)
	guestClient.WithoutRedirects().Get("/visitors").AssertRedirect("/login")

	client := tests.New(t)
	regularUser := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))

	client.Create(factories.WebsiteVisit, func(v *models.WebsiteVisit) {
		v.CountryCode = "ID"
		v.CountryName = "Indonesia"
		v.IPHash = "visitor-1"
		v.Path = "/"
	})
	client.Create(factories.WebsiteVisit, func(v *models.WebsiteVisit) {
		v.CountryCode = "US"
		v.CountryName = "United States"
		v.IPHash = "visitor-2"
		v.Path = "/promo"
	})
	client.Create(factories.WebsiteVisit, func(v *models.WebsiteVisit) {
		v.CountryCode = "JP"
		v.CountryName = "Japan"
		v.IPHash = "bot-1"
		v.DeviceType = "bot"
		v.IsBot = true
	})

	client.ActingAs(&regularUser).
		Get("/visitors").
		AssertForbidden()

	client.ActingAs(&admin).
		Get("/visitors").
		AssertOK().
		AssertInertia("Visitors/Index").
		AssertProp("report.summary.total_visits", 2).
		AssertProp("report.summary.unique_visitors", 2).
		AssertProp("report.summary.country_count", 2).
		AssertProp("report.summary.bot_visits", 1)

	client.ActingAs(&admin).
		Get("/visitors?include_bots=true").
		AssertOK().
		AssertInertia("Visitors/Index").
		AssertProp("report.summary.total_visits", 3).
		AssertProp("report.summary.country_count", 3)
}
