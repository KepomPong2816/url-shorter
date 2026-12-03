package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLinkCSVExportStreamsSanitizedRows(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "export-slug"
	})

	now := date.Now(client.Context())
	maliciousRef := "=cmd|' /C calc'!A0"
	maliciousUTM := "+SUM(1,2)"
	city := "Jakarta"
	targetLabel := "iOS App Store"

	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = now.Add(-1 * time.Hour)
		c.CountryCode = "ID"
		c.CountryName = "Indonesia"
		c.City = &city
		c.TargetLabel = &targetLabel
		c.IPHash = "abcdef1234567890abcdef1234567890"
		c.RefererHost = &maliciousRef
		c.UTMSource = &maliciousUTM
		c.IsBot = false
	})

	client.Create(factories.LinkClick.For("link", link), func(c *models.LinkClick) {
		c.ClickedAt = now.Add(-30 * time.Minute)
		c.DeviceType = models.DeviceBot
		c.IsBot = true
	})

	res := client.ActingAs(&owner).Get(fmt.Sprintf("/links/%d/export?range=7d", link.ID)).AssertOK()
	contentType := res.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/csv") {
		t.Fatalf("expected text/csv content type, got %q", contentType)
	}

	disposition := res.Header.Get("Content-Disposition")
	if !strings.Contains(disposition, "analytics-export-slug-") {
		t.Fatalf("unexpected Content-Disposition: %q", disposition)
	}

	body := res.Body
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected header + 1 non-bot row, got %d lines:\n%s", len(lines), body)
	}
	if !strings.Contains(lines[0], "clicked_at_utc,country_code,country_name,city,target_label,device_type,browser") {
		t.Fatalf("unexpected CSV header: %s", lines[0])
	}
	if !strings.Contains(lines[1], ",ID,Indonesia,Jakarta,iOS App Store,") {
		t.Fatalf("expected geolocation & target_label columns in CSV row, got: %s", lines[1])
	}
	if !strings.Contains(lines[1], "'=cmd") || !strings.Contains(lines[1], "'+SUM(1,2)") {
		t.Fatalf("expected formula-injection cells to be sanitized with leading quote, got: %s", lines[1])
	}
	if !strings.Contains(lines[1], "abcdef123456") {
		t.Fatalf("expected 12-char visitor_hash prefix in row: %s", lines[1])
	}

	// Tenant isolation
	client.ActingAs(&other).Get(fmt.Sprintf("/links/%d/export", link.ID)).AssertNotFound()
}
