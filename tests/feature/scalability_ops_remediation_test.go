package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func TestSearchEscapingAndBulkImportLimits(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	otherCamp := client.Create(factories.Campaign.For("user", other), func(c *models.Campaign) {
		c.Name = "Other Secret Campaign"
	})

	// 1. LIKE wildcard '%' in search is escaped
	client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "percent-target"
	})
	res := client.ActingAs(&owner).Get("/links?q=%25").AssertOK().AssertInertia("Links/Index")
	if strings.Contains(res.Body, `"slug":"percent-target"`) {
		t.Fatalf("unescaped '%%' wildcard matched unrelated link")
	}

	// 2. Bulk import: reordered headers, 200-row limit, >2MiB limit, campaign IDOR
	reorderedCSV := "slug,original_url,title\nreordered-one,https://example.org/reordered,Reordered Title\n"
	summary, err := actions.BulkImportLinksCSV(client.Context(), owner.ID, strings.NewReader(reorderedCSV), nil, nil, 200)
	if err != nil {
		t.Fatal(err)
	}
	if summary.CreatedCount != 1 || summary.Results[0].Slug != "reordered-one" {
		t.Fatalf("unexpected reordered CSV summary: %+v", summary)
	}

	oversized := strings.Repeat("a", 2*1024*1024+50)
	if _, err := actions.BulkImportLinksCSV(client.Context(), owner.ID, strings.NewReader(oversized), nil, nil, 200); err == nil {
		t.Fatalf("expected error for >2MiB CSV input")
	}

	var rows201 strings.Builder
	rows201.WriteString("original_url\n")
	for i := range 201 {
		fmt.Fprintf(&rows201, "https://example.org/item-%d\n", i)
	}
	capSummary, err := actions.BulkImportLinksCSV(client.Context(), owner.ID, strings.NewReader(rows201.String()), nil, nil, 200)
	if err != nil {
		t.Fatal(err)
	}
	if capSummary.CreatedCount != 200 || capSummary.FailedCount != 1 {
		t.Fatalf("expected 200 created and 1 skipped over limit, got %+v", capSummary)
	}

	// Cross-tenant campaign IDOR check in POST /links/bulk
	client.ActingAs(&owner).From("/links/bulk").Post("/links/bulk", url.Values{
		"csv_text":    {"https://example.org/idor-bulk"},
		"campaign_id": {fmt.Sprintf("%d", otherCamp.ID)},
	}).AssertRedirect("/links/bulk").AssertInvalid("campaign_id")
	client.AssertDatabaseMissing("links", db.Values{"original_url": "https://example.org/idor-bulk"})
}

func TestCLICommandsAndDemoSeederSafety(t *testing.T) {
	client := tests.New(t)

	client.Command("system:status").
		AssertSuccessful().
		AssertErrorOutputContains("Database: ok").
		AssertErrorOutputContains("Cache store:")

	client.Command("analytics:aggregate-daily --days=0").AssertFailed()
	client.Command("analytics:aggregate-daily --all").AssertSuccessful()
	client.Command("links:prune-expired --days=30 --dry-run").AssertSuccessful()

	// Demo seeder is idempotent in non-production
	client.Seed("demo").Seed("demo")
	client.AssertDatabaseHas("users", db.Values{
		"email":    "demo@shortify.test",
		"is_admin": true,
	})

	// Demo seeder refuses production environment
	prodClient := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
	}))
	for _, seeder := range seeders.All {
		if seeder.Name == "demo" {
			if err := seeder.Run(prodClient.Context()); err == nil {
				t.Fatalf("expected demo seeder to refuse APP_ENV=production")
			}
		}
	}
}
