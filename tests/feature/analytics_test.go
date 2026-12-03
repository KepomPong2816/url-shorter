package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLinkAnalyticsFiltersAndTenantIsolation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "analytics-link"
	})

	now := date.Now(client.Context())

	// Recent mobile click
	ref := "l.instagram.com"
	cityJakarta := "Jakarta"
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = now.Add(-2 * time.Hour)
		c.CountryCode = "ID"
		c.CountryName = "Indonesia"
		c.City = &cityJakarta
		c.IPHash = "hash-user-a"
		c.DeviceType = models.DeviceMobile
		c.Browser = "Safari"
		c.OS = "iOS"
		c.TrafficSource = models.SourceSocial
		c.RefererHost = &ref
		c.IsBot = false
	})

	// Same visitor second click (desktop)
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = now.Add(-1 * time.Hour)
		c.CountryCode = "ID"
		c.CountryName = "Indonesia"
		c.City = &cityJakarta
		c.IPHash = "hash-user-a"
		c.DeviceType = models.DeviceDesktop
		c.Browser = "Chrome"
		c.OS = "Windows"
		c.TrafficSource = models.SourceDirect
		c.IsBot = false
	})

	// Bot click
	cityTokyo := "Tokyo"
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = now.Add(-30 * time.Minute)
		c.CountryCode = "JP"
		c.CountryName = "Japan"
		c.City = &cityTokyo
		c.IPHash = "hash-bot"
		c.DeviceType = models.DeviceBot
		c.Browser = "Bot"
		c.OS = "Bot"
		c.IsBot = true
	})

	// Old click (20 days ago)
	cityNYC := "New York"
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = now.Add(-20 * 24 * time.Hour)
		c.CountryCode = "US"
		c.CountryName = "United States"
		c.City = &cityNYC
		c.IPHash = "hash-user-b"
		c.DeviceType = models.DeviceDesktop
		c.IsBot = false
	})

	// Default range=7d, exclude_bots=true => 2 human clicks, 1 unique visitor, 1 bot_clicks reported, Indonesia/Jakarta
	client.ActingAs(&owner).Get(fmt.Sprintf("/links/%d", link.ID)).
		AssertOK().
		AssertInertia("Links/Show").
		AssertProp("analytics.summary.total_clicks", 2).
		AssertProp("analytics.summary.unique_visitors", 1).
		AssertProp("analytics.summary.bot_clicks", 1).
		AssertProp("analytics.countries.0.country_code", "ID").
		AssertProp("analytics.cities.0.city", "Jakarta")

	// 30d with include bots (exclude_bots=false) => 4 total clicks (2 + 1 bot + 1 old)
	client.ActingAs(&owner).Get(fmt.Sprintf("/links/%d?range=30d&exclude_bots=false", link.ID)).
		AssertOK().
		AssertProp("analytics.summary.total_clicks", 4).
		AssertProp("analytics.summary.unique_visitors", 3)

	// Cross-tenant isolation returns 404
	client.ActingAs(&other).Get(fmt.Sprintf("/links/%d", link.ID)).AssertNotFound()
}
