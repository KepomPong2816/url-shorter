package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestBulkTemplateAndCSVFileUpload(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/links/bulk").AssertOK().AssertInertia("Links/BulkImport")

	tplRes := client.ActingAs(&user).Get("/links/bulk/template").AssertOK()
	if !strings.Contains(tplRes.Header.Get("Content-Type"), "text/csv") {
		t.Fatalf("expected text/csv content type, got %q", tplRes.Header.Get("Content-Type"))
	}
	if !strings.Contains(tplRes.Body, "original_url,slug,title,campaign,tags,expires_at") {
		t.Fatalf("unexpected CSV template body: %s", tplRes.Body)
	}

	csvPayload := strings.Join([]string{
		"original_url,slug,title,campaign,tags,expires_at",
		"https://example.com/one,bulk-one,First Link,Launch Q4,social|twitter,",
		"https://example.com/two,,Second Link,,promo,",
		"https://example.com/bad-alias,login,Reserved Alias,,,",
		"ftp://invalid.example.com/file,bad-scheme,Bad Scheme,,,",
	}, "\n")

	res := client.ActingAs(&user).Upload("/links/bulk", nil, webtest.File{
		Field:   "file",
		Name:    "import.csv",
		Content: []byte(csvPayload),
	}).AssertRedirect("/links/bulk")

	summary := res.Flash[actions.BulkImportSummary]("bulkSummary")
	if summary.TotalRows != 4 || summary.CreatedCount != 2 || summary.FailedCount != 2 {
		t.Fatalf("unexpected bulk import summary: %+v", summary)
	}

	client.AssertDatabaseHas("links", db.Values{
		"user_id": user.ID,
		"slug":    "bulk-one",
	})
	client.AssertDatabaseHas("campaigns", db.Values{
		"user_id": user.ID,
		"slug":    "launch-q4",
	})
	client.AssertDatabaseHas("tags", db.Values{
		"user_id": user.ID,
		"slug":    "twitter",
	})

	link, err := model.Query[models.Link]().
		WhereEq("slug", "bulk-one").
		With("campaign", "tags").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if link.Campaign == nil || link.Campaign.Slug != "launch-q4" || len(link.Tags) != 2 {
		t.Fatalf("expected link to belong to launch-q4 with 2 tags, got %+v", link)
	}
}

func TestBulkImportFromPastedCSVTextWithDefaults(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	camp := client.Create(factories.Campaign.For("user", user), func(c *models.Campaign) {
		c.Name = "Default Folder"
		c.Slug = "default-folder"
	})

	res := client.ActingAs(&user).From("/links/bulk").Post("/links/bulk", url.Values{
		"csv_text":    {"https://example.com/paste-1,paste-one,Pasted One\nhttps://example.com/paste-2,paste-two,Pasted Two"},
		"campaign_id": {fmt.Sprintf("%d", camp.ID)},
		"tags":        {"newsletter, batch"},
	}).AssertRedirect("/links/bulk")

	summary := res.Flash[actions.BulkImportSummary]("bulkSummary")
	if summary.CreatedCount != 2 || summary.FailedCount != 0 {
		t.Fatalf("unexpected paste import summary: %+v", summary)
	}

	link, err := model.Query[models.Link]().WhereEq("slug", "paste-one").With("tags").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if link.CampaignID == nil || *link.CampaignID != camp.ID || len(link.Tags) != 2 {
		t.Fatalf("expected default campaign & 2 default tags, got campaign_id=%v tags=%d", link.CampaignID, len(link.Tags))
	}
}
