package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanManageCampaignsAndTagsWithIsolation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).Get("/campaigns").AssertOK().AssertInertia("Campaigns/Index")

	// Create campaign
	client.ActingAs(&owner).From("/campaigns").Post("/campaigns", url.Values{
		"name":        {"Ramadan Sale"},
		"description": {"Spring promo links"},
		"color":       {"emerald"},
	}).AssertRedirect("/campaigns")

	campaign, err := model.Query[models.Campaign]().
		WhereEq("user_id", owner.ID).
		WhereEq("slug", "ramadan-sale").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Update campaign
	client.ActingAs(&owner).From("/campaigns").Patch(fmt.Sprintf("/campaigns/%d", campaign.ID), url.Values{
		"name":  {"Ramadan Launch 2026"},
		"color": {"violet"},
	}).AssertRedirect("/campaigns")

	campaign, err = model.Find[models.Campaign](client.Context(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	if campaign.Slug != "ramadan-launch-2026" || campaign.Color != "violet" {
		t.Fatalf("unexpected updated campaign: %+v", campaign)
	}

	// Create tag
	client.ActingAs(&owner).From("/campaigns").Post("/tags", url.Values{
		"name":  {"Instagram"},
		"color": {"rose"},
	}).AssertRedirect("/campaigns")

	tag, err := model.Query[models.Tag]().
		WhereEq("user_id", owner.ID).
		WhereEq("slug", "instagram").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Cross-tenant isolation: other user cannot update/delete owner's campaign or tag
	client.ActingAs(&other).Patch(fmt.Sprintf("/campaigns/%d", campaign.ID), url.Values{
		"name": {"Hijack"},
	}).AssertNotFound()
	client.ActingAs(&other).Delete(fmt.Sprintf("/campaigns/%d", campaign.ID)).AssertNotFound()
	client.ActingAs(&other).Delete(fmt.Sprintf("/tags/%d", tag.ID)).AssertNotFound()

	// Other user cannot attach owner's campaign_id to their own link (IDOR protection)
	client.ActingAs(&other).PostJSON("/links", map[string]any{
		"original_url": "https://example.com/idor",
		"campaign_id":  campaign.ID,
	}).AssertStatus(http.StatusUnprocessableEntity)

	// Owner creates a link assigned to the campaign + tags, plus an untagged link
	client.ActingAs(&owner).From("/links").PostJSON("/links", map[string]any{
		"original_url": "https://example.com/campaign-target",
		"slug":         "camp-link",
		"campaign_id":  campaign.ID,
		"tags":         []string{"Instagram", "VIP"},
	}).AssertRedirect("/links")

	client.ActingAs(&owner).From("/links").PostJSON("/links", map[string]any{
		"original_url": "https://example.com/plain",
		"slug":         "plain-link",
	}).AssertRedirect("/links")

	// Filter links by campaign and tag
	client.ActingAs(&owner).Get("/links?campaign=ramadan-launch-2026").
		AssertOK().
		AssertInertia("Links/Index").
		AssertProp("links.total", 1)

	client.ActingAs(&owner).Get("/links?tag=vip").
		AssertOK().
		AssertInertia("Links/Index").
		AssertProp("links.total", 1)

	// Deleting campaign leaves link intact with campaign_id = NULL
	client.ActingAs(&owner).From("/campaigns").Delete(fmt.Sprintf("/campaigns/%d", campaign.ID)).AssertRedirect("/campaigns")
	client.AssertDatabaseHas("links", db.Values{
		"slug":        "camp-link",
		"campaign_id": nil,
	})

	// Owner can delete tag
	client.ActingAs(&owner).From("/campaigns").Delete(fmt.Sprintf("/tags/%d", tag.ID)).AssertRedirect("/campaigns")
	client.AssertDatabaseMissing("tags", db.Values{"id": tag.ID})
}
