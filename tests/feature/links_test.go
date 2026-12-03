package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsCanShortenURLsWithCustomAliasAndExpiry(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/shorten", url.Values{
		"original_url":    {"https://go.dev/doc"},
		"slug":            {"Go-Docs"},
		"expires_in_days": {"7"},
	}).AssertRedirect("/").AssertValid()

	client.AssertDatabaseHas("links", db.Values{
		"slug":            "go-docs",
		"original_url":    "https://go.dev/doc",
		"is_custom_alias": true,
		"is_active":       true,
	})
}

func TestShortenRejectsReservedSlugsAndUnsafeURLs(t *testing.T) {
	client := tests.New(t)

	client.From("/").Post("/shorten", url.Values{
		"original_url": {"javascript:alert(1)"},
		"slug":         {"dashboard"},
	}).AssertRedirect("/").AssertInvalid("original_url", "slug")

	client.From("/").Post("/shorten", url.Values{
		"original_url": {"http://localhost:8000/abc"},
	}).AssertRedirect("/").AssertInvalid("original_url")
}

func TestAuthenticatedUserCanManageOwnLinksWithTenantIsolation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).From("/links").Post("/links", url.Values{
		"original_url": {"https://example.com/produk"},
		"slug":         {"produk-baru"},
		"title":        {"Produk Baru"},
		"expires_at":   {time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)},
	}).AssertRedirect("/links")

	client.AssertDatabaseHas("links", db.Values{
		"user_id": owner.ID,
		"slug":    "produk-baru",
		"title":   "Produk Baru",
	})

	otherLink := client.Create(factories.Link.For("user", other))

	client.ActingAs(&owner).Patch(fmt.Sprintf("/links/%d", otherLink.ID), url.Values{
		"original_url": {"https://hijacked.example.com"},
	}).AssertNotFound()

	client.ActingAs(&owner).Delete(fmt.Sprintf("/links/%d", otherLink.ID)).AssertNotFound()

	ownerLink := client.Create(factories.Link.For("user", owner))

	client.ActingAs(&owner).From("/links").Patch(fmt.Sprintf("/links/%d", ownerLink.ID), url.Values{
		"original_url": {"https://example.com/updated"},
		"slug":         {"updated-slug"},
	}).AssertRedirect("/links")

	client.AssertDatabaseHas("links", db.Values{
		"id":           ownerLink.ID,
		"slug":         "updated-slug",
		"original_url": "https://example.com/updated",
	})

	client.ActingAs(&owner).From("/links").Delete(fmt.Sprintf("/links/%d", ownerLink.ID)).AssertRedirect("/links")
	client.AssertModelMissing(&models.Link{ID: ownerLink.ID})
}
