package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOwnerCanToggleLinkStatusAndDisableRedirect(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "toggle-me"
		l.OriginalURL = "https://example.com/target"
	})

	client.ActingAs(&other).Patch(fmt.Sprintf("/links/%d/status", link.ID), url.Values{
		"is_active": {"false"},
	}).AssertNotFound()

	client.ActingAs(&owner).From("/links").Patch(fmt.Sprintf("/links/%d/status", link.ID), url.Values{
		"is_active": {"false"},
	}).AssertRedirect("/links")

	client.AssertDatabaseHas("links", db.Values{
		"id":        link.ID,
		"is_active": false,
	})

	client.Get("/toggle-me").
		AssertStatus(http.StatusGone).
		AssertInertia("Links/Inactive")

	client.ActingAs(&owner).From("/links").Patch(fmt.Sprintf("/links/%d/status", link.ID), url.Values{
		"is_active": {"true"},
	}).AssertRedirect("/links")

	client.Get("/toggle-me").AssertRedirect("https://example.com/target")
}
