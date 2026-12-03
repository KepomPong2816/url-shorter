package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPublicRedirectWorksAndInvalidatesCacheOnUpdate(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "promo-kilat"
		l.OriginalURL = "https://example.com/v1"
	})

	client.WithoutRedirects().Get("/promo-kilat").
		AssertFound().
		AssertHeader("Location", "https://example.com/v1").
		AssertHeader("Cache-Control", "no-store, private")

	updated, err := model.Find[models.Link](client.Context(), link.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ClickCount != 1 {
		t.Fatalf("expected click_count 1, got %d", updated.ClickCount)
	}

	client.ActingAs(&user).From("/links").Patch(fmt.Sprintf("/links/%d", link.ID), url.Values{
		"original_url": {"https://example.com/v2"},
	}).AssertRedirect("/links")

	client.WithoutRedirects().Get("/promo-kilat").AssertFound().AssertHeader("Location", "https://example.com/v2")
}

func TestExpiredLinkReturnsNotFound(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	expires := date.Now(client.Context()).Add(2 * time.Hour)
	link := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "flash-sale"
		l.ExpiresAt = &expires
	})

	client.Get("/flash-sale").AssertRedirect(link.OriginalURL)

	client.Travel(3 * time.Hour)

	client.Get("/flash-sale").
		AssertNotFound().
		AssertInertia("Error").
		AssertProp("error.status", 404)
}

func TestUnknownSlugReturnsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/tidak-ada-sama-sekali").AssertNotFound()
}
