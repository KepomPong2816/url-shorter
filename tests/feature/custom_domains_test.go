package feature_test

import (
	"context"
	"fmt"
	"net"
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

type fakeDNSResolver struct {
	cnames map[string]string
	txts   map[string][]string
}

func (f *fakeDNSResolver) LookupCNAME(_ context.Context, host string) (string, error) {
	if cname, ok := f.cnames[actions.NormalizeDomainHost(host)]; ok {
		return cname, nil
	}
	return "", &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

func (f *fakeDNSResolver) LookupTXT(_ context.Context, name string) ([]string, error) {
	if recs, ok := f.txts[actions.NormalizeDomainHost(name)]; ok {
		return recs, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

func TestCustomDomainCRUDDNSVerificationAndBrandedRedirect(t *testing.T) {
	client := tests.New(t)
	resolver := &fakeDNSResolver{
		cnames: make(map[string]string),
		txts:   make(map[string][]string),
	}
	t.Cleanup(actions.SetDNSResolver(resolver))

	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	_, ownerToken, err := actions.CreateAPIToken(client.Context(), owner.ID, "Domain Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Owner adds a custom domain
	client.ActingAs(&owner).From("/settings/domains").Post("/settings/domains", url.Values{
		"domain": {"https://Go.MyBrand.com/"},
	}).AssertRedirect("/settings/domains").AssertValid()

	client.AssertDatabaseHas("custom_domains", db.Values{
		"user_id": owner.ID,
		"domain":  "go.mybrand.com",
		"status":  models.DomainStatusPending,
	})

	domain, err := model.Query[models.CustomDomain]().WhereEq("domain", "go.mybrand.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Verification fails when DNS records are absent
	client.ActingAs(&owner).
		From("/settings/domains").
		Post(fmt.Sprintf("/settings/domains/%d/verify", domain.ID), nil).
		AssertRedirect("/settings/domains")

	failedDomain, err := model.Find[models.CustomDomain](client.Context(), domain.ID)
	if err != nil {
		t.Fatal(err)
	}
	if failedDomain.Status != models.DomainStatusFailed || failedDomain.LastError == nil {
		t.Fatalf("expected failed status with last_error, got %+v", failedDomain)
	}

	// Binding an unverified domain to a link is rejected
	client.ActingAs(&owner).From("/links").Post("/links", url.Values{
		"original_url":     {"https://example.com/unverified"},
		"slug":             {"unverified-brand"},
		"custom_domain_id": {fmt.Sprintf("%d", domain.ID)},
	}).AssertRedirect("/links").AssertInvalid("custom_domain_id")

	// Add matching TXT record and verify
	resolver.txts["_shortify.go.mybrand.com"] = []string{domain.VerificationToken}
	client.ActingAs(&owner).
		From("/settings/domains").
		Post(fmt.Sprintf("/settings/domains/%d/verify", domain.ID), nil).
		AssertRedirect("/settings/domains")

	verifiedDomain, err := model.Find[models.CustomDomain](client.Context(), domain.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verifiedDomain.Status != models.DomainStatusVerified || verifiedDomain.VerifiedAt == nil {
		t.Fatalf("expected verified status, got %+v", verifiedDomain)
	}

	// Second domain: CNAME alone must NOT verify ownership (anti-hijack)
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON("/api/v1/domains", map[string]any{
			"domain": "lnk.otherbrand.com",
		}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("data.domain", "lnk.otherbrand.com")

	cnameDomain, err := model.Query[models.CustomDomain]().WhereEq("domain", "lnk.otherbrand.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	resolver.cnames["lnk.otherbrand.com"] = actions.CNAMEVerificationTarget(client.Context()) + "."
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON(fmt.Sprintf("/api/v1/domains/%d/verify", cnameDomain.ID), map[string]any{}).
		AssertOK().
		AssertJSONPath("verified", false).
		AssertJSONPath("data.status", models.DomainStatusFailed)

	// Another user is not squatted by owner's unverified domain and can verify with TXT
	client.ActingAs(&other).From("/settings/domains").Post("/settings/domains", url.Values{
		"domain": {"lnk.otherbrand.com"},
	}).AssertRedirect("/settings/domains").AssertValid()

	otherDomain, err := model.Query[models.CustomDomain]().
		WhereEq("user_id", other.ID).
		WhereEq("domain", "lnk.otherbrand.com").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	resolver.txts["_shortify.lnk.otherbrand.com"] = []string{otherDomain.VerificationToken}
	client.ActingAs(&other).
		From("/settings/domains").
		Post(fmt.Sprintf("/settings/domains/%d/verify", otherDomain.ID), nil).
		AssertRedirect("/settings/domains")

	verifiedOther, err := model.Find[models.CustomDomain](client.Context(), otherDomain.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verifiedOther.Status != models.DomainStatusVerified {
		t.Fatalf("expected other user's TXT verification to succeed and reclaim unverified domain, got %+v", verifiedOther)
	}

	// Create branded link on verified custom domain via API v1
	client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON("/api/v1/links", map[string]any{
			"original_url":     "https://example.com/brand-launch",
			"slug":             "brand-go",
			"custom_domain_id": domain.ID,
		}).
		AssertStatus(http.StatusCreated).
		AssertJSONPath("data.short_url", "https://go.mybrand.com/brand-go").
		AssertJSONPath("data.custom_domain.domain", "go.mybrand.com")

	// Also create a regular unbranded link
	client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "default-only"
		l.OriginalURL = "https://example.com/default-only"
	})

	// Host-aware redirect succeeds on matching custom host, 404 for unassigned slug on that host
	client.WithHeader("Host", "go.mybrand.com").
		WithoutRedirects().
		Get("/brand-go").
		AssertFound()

	client.WithHeader("Host", "go.mybrand.com").
		Get("/default-only").
		AssertNotFound()

	client.WithHeader("Host", "lnk.otherbrand.com").
		Get("/brand-go").
		AssertNotFound()

	// Tenant isolation: another user cannot verify, use, or delete owner's custom domain
	client.ActingAs(&other).
		Post(fmt.Sprintf("/settings/domains/%d/verify", domain.ID), nil).
		AssertNotFound()

	client.ActingAs(&other).From("/links").Post("/links", url.Values{
		"original_url":     {"https://example.com/steal-domain"},
		"custom_domain_id": {fmt.Sprintf("%d", domain.ID)},
	}).AssertRedirect("/links").AssertInvalid("custom_domain_id")

	client.ActingAs(&other).
		Delete(fmt.Sprintf("/settings/domains/%d", domain.ID)).
		AssertNotFound()
}
