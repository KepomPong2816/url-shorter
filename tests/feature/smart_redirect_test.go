package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDeviceTargetingRoutesByOSAndFallsBackToDefault(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "app-download"
		l.OriginalURL = "https://example.com/web-fallback"
	})

	iosMatch := models.MatchIOS
	client.Create(factories.LinkTarget.For("link", link), func(tgt *models.LinkTarget) {
		tgt.RuleType = models.RuleTypeDevice
		tgt.MatchValue = &iosMatch
		tgt.Label = "iOS App Store"
		tgt.TargetURL = "https://example.com/ios-store"
		tgt.Priority = 1
	})

	androidMatch := models.MatchAndroid
	client.Create(factories.LinkTarget.For("link", link), func(tgt *models.LinkTarget) {
		tgt.RuleType = models.RuleTypeDevice
		tgt.MatchValue = &androidMatch
		tgt.Label = "Google Play"
		tgt.TargetURL = "https://example.com/play-store"
		tgt.Priority = 2
	})

	// iOS request
	client.WithoutRedirects().
		WithHeader("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1").
		Get("/app-download").
		AssertFound().
		AssertHeader("Location", "https://example.com/ios-store")

	// Android request
	client.WithoutRedirects().
		WithHeader("User-Agent", "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 Chrome/128.0.0.0 Mobile Safari/537.36").
		Get("/app-download").
		AssertFound().
		AssertHeader("Location", "https://example.com/play-store")

	// Desktop request -> fallback
	client.WithoutRedirects().
		WithHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/128.0.0.0").
		Get("/app-download").
		AssertFound().
		AssertHeader("Location", "https://example.com/web-fallback")

	client.AssertDatabaseHas("link_clicks", db.Values{
		"link_id":      link.ID,
		"target_label": "iOS App Store",
	})
	client.AssertDatabaseHas("link_clicks", db.Values{
		"link_id":      link.ID,
		"target_label": "Google Play",
	})
	client.AssertDatabaseHas("link_clicks", db.Values{
		"link_id":      link.ID,
		"target_label": "Default",
	})
}

func TestABSplitTestingIsStickyAndWeightedAndInvalidatesCache(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "ab-landing"
		l.OriginalURL = "https://example.com/default"
	})

	varA := client.Create(factories.LinkTarget.For("link", link), func(tgt *models.LinkTarget) {
		tgt.RuleType = models.RuleTypeSplit
		tgt.Label = "Variant A"
		tgt.TargetURL = "https://example.com/var-a"
		tgt.Weight = 70
	})

	varB := client.Create(factories.LinkTarget.For("link", link), func(tgt *models.LinkTarget) {
		tgt.RuleType = models.RuleTypeSplit
		tgt.Label = "Variant B"
		tgt.TargetURL = "https://example.com/var-b"
		tgt.Weight = 30
	})

	// Same visitor receives identical variant consistently (sticky bucket)
	firstRes := client.WithoutRedirects().
		WithIP("103.10.10.1").
		WithHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0").
		Get("/ab-landing").
		AssertFound()
	stickyLocation := firstRes.Header.Get("Location")

	for range 3 {
		client.WithoutRedirects().
			WithIP("103.10.10.1").
			WithHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0").
			Get("/ab-landing").
			AssertFound().
			AssertHeader("Location", stickyLocation)
	}

	// Across 100 distinct IPs, both variants receive traffic with A > B
	countA, countB := 0, 0
	for i := range 100 {
		res := client.WithoutRedirects().
			WithIP(fmt.Sprintf("103.10.20.%d", i+1)).
			WithHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0").
			Get("/ab-landing").
			AssertFound()
		switch res.Header.Get("Location") {
		case varA.TargetURL:
			countA++
		case varB.TargetURL:
			countB++
		}
	}
	if countA == 0 || countB == 0 || countA <= countB {
		t.Fatalf("unexpected 70/30 split distribution: countA=%d, countB=%d", countA, countB)
	}

	// Pausing Variant A immediately invalidates cache and routes remaining traffic to Variant B
	client.ActingAs(&owner).From(fmt.Sprintf("/links/%d", link.ID)).
		Patch(fmt.Sprintf("/links/%d/targets/%d", link.ID, varA.ID), url.Values{
			"is_active": {"false"},
		}).AssertRedirect(fmt.Sprintf("/links/%d", link.ID))

	client.WithoutRedirects().
		WithIP("103.10.10.1").
		WithHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/130.0").
		Get("/ab-landing").
		AssertFound().
		AssertHeader("Location", varB.TargetURL)
}

func TestLinkTargetsCRUDIsolationAndAPIStats(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "smart-api"
	})
	otherLink := client.Create(factories.Link.For("user", other), func(l *models.Link) {
		l.Slug = "other-link"
	})

	_, ownerToken, err := actions.CreateAPIToken(client.Context(), owner.ID, "Targets Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create device rule via API
	createRes := client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON(fmt.Sprintf("/api/v1/links/%d/targets", link.ID), map[string]any{
			"rule_type":   "device",
			"match_value": "ios",
			"label":       "iOS Landing",
			"target_url":  "https://example.com/ios",
			"priority":    1,
		}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("data.label", "iOS Landing")

	var created struct {
		Data models.LinkTarget `json:"data"`
	}
	created = createRes.JSON[struct {
		Data models.LinkTarget `json:"data"`
	}]()

	// Unsafe URL returns 422
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON(fmt.Sprintf("/api/v1/links/%d/targets", link.ID), map[string]any{
			"rule_type":  "split",
			"label":      "Bad",
			"target_url": "javascript:alert(1)",
		}).
		AssertStatus(http.StatusUnprocessableEntity)

	// Cross-tenant isolation returns 404
	client.ActingAs(&other).Post(fmt.Sprintf("/links/%d/targets", link.ID), url.Values{
		"rule_type":  {"split"},
		"label":      {"Hijack"},
		"target_url": {"https://example.com/hijack"},
	}).AssertNotFound()

	// Wrong parent link returns 404
	client.ActingAs(&owner).Delete(fmt.Sprintf("/links/%d/targets/%d", otherLink.ID, created.Data.ID)).AssertNotFound()

	// List targets via API
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get(fmt.Sprintf("/api/v1/links/%d/targets", link.ID)).
		AssertOK().
		AssertJSONCount("data", 1)

	// Trigger click & verify data.targets on /stats
	client.WithoutRedirects().
		WithHeader("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)").
		Get("/smart-api").
		AssertFound()

	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Get(fmt.Sprintf("/api/v1/links/%d/stats?range=7d", link.ID)).
		AssertOK().
		AssertJSONPath("data.targets.0.target_label", "iOS Landing").
		AssertJSONPath("data.targets.0.clicks", 1)

	// Delete target via API
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		Delete(fmt.Sprintf("/api/v1/links/%d/targets/%d", link.ID, created.Data.ID)).
		AssertStatus(http.StatusNoContent)

	count, err := model.Query[models.LinkTarget]().WhereEq("link_id", link.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("expected 0 remaining targets, got %d", count)
	}
}
