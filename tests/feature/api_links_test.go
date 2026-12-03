package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAPIRequiresValidBearerToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/api/v1/links").AssertStatus(http.StatusUnauthorized)
	client.WithHeader("Authorization", "Bearer invalid-token").Get("/api/v1/links").AssertStatus(http.StatusUnauthorized)

	expiredToken, plainExpired, err := actions.CreateAPIToken(client.Context(), user.ID, "Expired", nil)
	if err != nil {
		t.Fatal(err)
	}
	past := date.Now(client.Context()).Add(-1 * time.Hour)
	expiredToken.ExpiresAt = &past
	if err := model.Save(client.Context(), &expiredToken); err != nil {
		t.Fatal(err)
	}

	client.WithHeader("Authorization", "Bearer "+plainExpired).Get("/api/v1/links").AssertStatus(http.StatusUnauthorized)
}

func TestAPILinksCRUDStatsQRAndTenantIsolation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	_, ownerToken, err := actions.CreateAPIToken(client.Context(), owner.ID, "Owner Key", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, otherToken, err := actions.CreateAPIToken(client.Context(), other.ID, "Other Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	campaign := client.Create(factories.Campaign.For("user", owner), func(c *models.Campaign) {
		c.Name = "API Folder"
		c.Slug = "api-folder"
	})

	// /me
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get("/api/v1/me").
		AssertOK().
		AssertJSONPath("data.email", owner.Email)

	// POST /api/v1/links
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON("/api/v1/links", map[string]any{
			"original_url": "https://example.com/api-launch",
			"slug":         "api-launch",
			"title":        "API Launch",
			"campaign_id":  campaign.ID,
			"tags":         []string{"api", "release"},
		}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("data.slug", "api-launch").
		AssertJSONPath("data.title", "API Launch").
		AssertJSONPath("data.campaign.slug", "api-folder").
		AssertJSONCount("data.tags", 2)

	link, err := model.Query[models.Link]().WhereEq("slug", "api-launch").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// GET /api/v1/links + campaign/tag filter + GET /api/v1/links/{link}
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get("/api/v1/links?q=api-launch&campaign=api-folder&tag=release").
		AssertOK().
		AssertJSONPath("meta.total", 1)

	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get(fmt.Sprintf("/api/v1/links/%d", link.ID)).
		AssertOK().
		AssertJSONPath("data.slug", "api-launch")

	// Cross-tenant isolation returns 404
	client.WithHeader("Authorization", "Bearer "+otherToken).
		Get(fmt.Sprintf("/api/v1/links/%d", link.ID)).
		AssertNotFound()

	// Partial PATCH keeps existing fields unless sent, and allows clearing nullable fields
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PatchJSON(fmt.Sprintf("/api/v1/links/%d", link.ID), map[string]any{
			"is_active": false,
			"title":     nil,
		}).
		AssertOK().
		AssertJSONPath("data.slug", "api-launch").
		AssertJSONPath("data.is_active", false)

	// Invalid partial PATCH returns 422
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PatchJSON(fmt.Sprintf("/api/v1/links/%d", link.ID), map[string]any{
			"slug": "login",
		}).
		AssertStatus(http.StatusUnprocessableEntity)

	// Stats endpoint
	city := "Bandung"
	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = date.Now(client.Context()).Add(-1 * time.Hour)
		c.CountryCode = "ID"
		c.CountryName = "Indonesia"
		c.City = &city
		c.IsBot = false
	})

	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get(fmt.Sprintf("/api/v1/links/%d/stats?range=7d", link.ID)).
		AssertOK().
		AssertJSONPath("data.summary.total_clicks", 1).
		AssertJSONPath("data.link.slug", "api-launch").
		AssertJSONPath("data.countries.0.country_code", "ID").
		AssertJSONPath("data.cities.0.city", "Bandung")

	// QR endpoint (SVG & PNG)
	svgRes := client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get(fmt.Sprintf("/api/v1/links/%d/qr?format=svg", link.ID)).
		AssertOK()
	if !strings.Contains(svgRes.Body, "<svg") {
		t.Fatalf("expected SVG response, got %q", svgRes.Body)
	}

	pngRes := client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get(fmt.Sprintf("/api/v1/links/%d/qr?format=png&size=256", link.ID)).
		AssertOK()
	if !strings.Contains(pngRes.Header.Get("Content-Type"), "image/png") {
		t.Fatalf("expected image/png content type, got %q", pngRes.Header.Get("Content-Type"))
	}

	// DELETE /api/v1/links/{link} -> 204
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Delete(fmt.Sprintf("/api/v1/links/%d", link.ID)).
		AssertStatus(http.StatusNoContent)

	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get(fmt.Sprintf("/api/v1/links/%d", link.ID)).
		AssertNotFound()
}
