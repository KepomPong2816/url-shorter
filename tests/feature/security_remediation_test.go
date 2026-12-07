package feature_test

import (
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/rules"
	"app/tests"
)

func TestSSRFDefenseCoversPortsCustomDomainsRedirectsAndGuestShorten(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL":             "https://shortify.test",
		"AUTO_FETCH_METADATA": "true",
	}))
	httpFake := httpclienttest.New(client).Respond("*", httpclienttest.Text("<html><title>Should Not Fetch</title></html>"))

	ctx := client.Context()
	owner := client.Create(factories.User)
	unverified := client.Create(factories.User.State(factories.Unverified))

	client.Create(factories.CustomDomain.For("user", owner).State(factories.VerifiedDomain), func(d *models.CustomDomain) {
		d.Domain = "go.verified-brand.example"
	})

	blockedURLs := []string{
		"https://shortify.test./abc",
		"https://shortify.test:443/abc",
		"https://go.verified-brand.example/xyz",
		"http://[64:ff9b::7f00:1]/secret",
		"http://192.0.2.10/test-net",
		"http://198.18.0.5/benchmark",
		"http://[2001:db8::1]/doc",
	}
	for _, raw := range blockedURLs {
		if err := rules.CheckURLSafety(ctx, raw); err == nil {
			t.Fatalf("expected CheckURLSafety to block %q", raw)
		}
	}

	if !rules.IsDisallowedAddr(netip.MustParseAddr("64:ff9b::1")) {
		t.Fatalf("expected NAT64 address to be disallowed")
	}
	if !rules.IsDisallowedAddr(netip.MustParseAddr("192.0.2.5")) {
		t.Fatalf("expected TEST-NET-1 address to be disallowed")
	}
	if rules.IsDisallowedAddr(netip.MustParseAddr("1.1.1.1")) {
		t.Fatalf("expected public IPv4 1.1.1.1 to be allowed")
	}

	// Redirect policy must block redirects to private hosts and reject redirects when maxRedirects == 0
	policy := rules.SafeRedirectPolicy(ctx, 3)
	reqInternal, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1/admin", nil)
	if err := policy(reqInternal, []*http.Request{{}}); err == nil {
		t.Fatalf("expected redirect policy to block redirect to 127.0.0.1")
	}
	reqPublic, _ := http.NewRequest(http.MethodGet, "https://example.org/next", nil)
	noRedirectPolicy := rules.SafeRedirectPolicy(ctx, 0)
	if err := noRedirectPolicy(reqPublic, []*http.Request{{}}); err == nil {
		t.Fatalf("expected zero-redirect policy to reject redirects")
	}

	// Guest POST /shorten must NOT trigger outbound metadata fetches
	client.From("/").Post("/shorten", url.Values{
		"original_url": {"https://example.org/guest-no-ssrf"},
		"slug":         {"guest-no-ssrf"},
	}).AssertRedirect("/")
	httpFake.AssertSentCount(0)

	// Unverified logged-in user receives public /qr/{slug} URL (not /links/{id}/qr which redirects to /email/verify)
	res := client.ActingAs(&unverified).
		Post("/shorten", url.Values{
			"original_url": {"https://example.org/unverified-qr"},
			"slug":         {"unverified-qr"},
		}).
		AssertRedirect("/")
	latestView := res.Flash[actions.LinkView]("latestLink")
	if latestView.Slug != "unverified-qr" {
		t.Fatalf("expected latestLink flash for unverified-qr, got %+v", latestView)
	}
	if !strings.HasPrefix(latestView.QRSVGURL, "/qr/unverified-qr") {
		t.Fatalf("expected public QR URL for unverified user, got %q", latestView.QRSVGURL)
	}
	httpFake.AssertSentCount(0)

	// Metadata endpoint hides raw internal errors
	_, ownerToken, err := actions.CreateAPIToken(ctx, owner.ID, "Meta Key", nil)
	if err != nil {
		t.Fatal(err)
	}
	badMetaLink := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.OriginalURL = "http://127.0.0.1:9/internal-port"
	})
	metaRes := client.WithHeader("Authorization", "Bearer "+ownerToken).
		PostJSON(fmt.Sprintf("/api/v1/links/%d/metadata", badMetaLink.ID), map[string]any{}).
		AssertStatus(http.StatusUnprocessableEntity)
	if strings.Contains(metaRes.Body, "Private, local") || strings.Contains(metaRes.Body, "127.0.0.1") {
		t.Fatalf("expected generic metadata error, got %s", metaRes.Body)
	}
}

func TestPostUnlockHardeningPreventsLimitBypassAndPasswordOracle(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	// 1. Unprotected link with max_clicks=1 cannot bypass click limit or recording via POST /unlock/{code}
	limitOne := int64(1)
	client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "open-limited"
		l.OriginalURL = "https://example.com/open-limited"
		l.MaxClicks = &limitOne
	})

	client.WithoutRedirects().
		Post("/unlock/open-limited", url.Values{"password": {"anything"}}).
		AssertRedirect("/open-limited")

	client.WithoutRedirects().
		Get("/open-limited").
		AssertFound()

	// Limit now reached -> POST /unlock and GET / both reject with 410 Gone
	client.WithoutRedirects().
		Get("/open-limited").
		AssertStatus(http.StatusGone).
		AssertInertia("Links/Inactive")

	// 2. Exhausted password-protected link returns 410 Gone BEFORE checking password (no oracle)
	pwHash, err := hash.Make(client.Context(), "secret123")
	if err != nil {
		t.Fatal(err)
	}
	domain := client.Create(factories.CustomDomain.For("user", owner).State(factories.VerifiedDomain), func(d *models.CustomDomain) {
		d.Domain = "go.unlock-brand.example"
	})
	protectedLink := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "pw-exhausted"
		l.OriginalURL = "https://example.com/pw-exhausted"
		l.PasswordHash = &pwHash
		l.MaxClicks = &limitOne
		l.ClickCount = 0
		l.CustomDomainID = &domain.ID
	})

	// Unlock works on custom domain host while quota remains
	client.WithHeader("Host", "go.unlock-brand.example").
		WithoutRedirects().
		From("/unlock/pw-exhausted").
		Post("/unlock/pw-exhausted", url.Values{"password": {"secret123"}}).
		AssertRedirect("https://example.com/pw-exhausted")

	// Now exhausted -> wrong password still returns 410 Gone (not password validation error)
	client.WithoutRedirects().
		Post("/unlock/pw-exhausted", url.Values{"password": {"wrong-guess"}}).
		AssertStatus(http.StatusGone).
		AssertInertia("Links/Inactive").
		AssertProp("reason", "limit_reached")

	client.AssertDatabaseHas("links", db.Values{
		"id":          protectedLink.ID,
		"click_count": 1,
	})
}

func TestSingleLimitReachedWebhookAndWebhookLifecycleHardening(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	httpFake := httpclienttest.New(client).
		Respond("hooks.example.com/ok*", httpclienttest.Text(`{"accepted":true}`)).
		Respond("hooks.example.com/fail*", httpclienttest.Status(http.StatusInternalServerError))

	owner := client.Create(factories.User)
	limitTwo := int64(2)
	client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "two-limit"
		l.OriginalURL = "https://example.com/two-limit"
		l.MaxClicks = &limitTwo
	})

	// Two queued clicks hit max_clicks=2
	client.WithoutRedirects().Get("/two-limit").AssertFound()
	client.WithoutRedirects().Get("/two-limit").AssertFound()
	client.WithoutRedirects().Get("/two-limit").AssertStatus(http.StatusGone)

	dispatched := queued.Pushed[jobs.RecordClick]()
	if len(dispatched) != 2 {
		t.Fatalf("expected 2 RecordClick jobs, got %d", len(dispatched))
	}
	if dispatched[0].Job.LimitReached {
		t.Fatalf("first click should not have LimitReached=true")
	}
	if !dispatched[1].Job.LimitReached {
		t.Fatalf("second click reaching max_clicks must have LimitReached=true")
	}

	// Create webhook subscribed to link.limit_reached with secret length check
	client.ActingAs(&owner).From("/settings/webhooks").Post("/settings/webhooks", url.Values{
		"name":     {"Too Short"},
		"url":      {"https://hooks.example.com/ok"},
		"secret":   {"short"},
		"events[]": {models.WebhookEventLinkLimitReached},
	}).AssertRedirect("/settings/webhooks").AssertInvalid("secret")

	client.ActingAs(&owner).From("/settings/webhooks").Post("/settings/webhooks", url.Values{
		"name":     {"Limit Watcher"},
		"url":      {"https://hooks.example.com/ok"},
		"secret":   {"custom-secret-key-123456"},
		"events[]": {models.WebhookEventLinkLimitReached},
	}).AssertRedirect("/settings/webhooks").AssertValid()

	hook, err := model.Query[models.Webhook]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hook.SecretPreview(), "custom••") || strings.Contains(hook.SecretPreview(), "key-123456") {
		t.Fatalf("expected truncated 6-char SecretPreview, got %q", hook.SecretPreview())
	}

	// Execute both queued click jobs -> link.limit_reached must be queued once
	for _, entry := range dispatched {
		if err := entry.Job.Handle(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	queued.AssertPushedTimes[jobs.DeliverWebhook](1)

	// Run queued webhook delivery job + test failing 500 endpoint
	for _, whEntry := range queued.Pushed[jobs.DeliverWebhook]() {
		if err := whEntry.Job.Handle(client.Context()); err != nil {
			t.Fatal(err)
		}
	}
	httpFake.AssertSentCount(1)

	client.ActingAs(&owner).From("/settings/webhooks").Patch(fmt.Sprintf("/settings/webhooks/%d", hook.ID), url.Values{
		"name": {"Updated Watcher"},
		"url":  {"https://hooks.example.com/fail"},
	}).AssertRedirect("/settings/webhooks").AssertValid()

	res := client.ActingAs(&owner).From("/settings/webhooks").Post(fmt.Sprintf("/settings/webhooks/%d/test", hook.ID), nil).
		AssertRedirect("/settings/webhooks")
	if errFlash := res.Flash[string]("error"); errFlash == "" {
		t.Fatalf("expected flash error on HTTP 500 webhook test")
	}

	client.AssertDatabaseHas("webhook_deliveries", db.Values{
		"webhook_id": hook.ID,
		"event_type": models.WebhookEventTest,
		"succeeded":  false,
	})
	failDelivery, err := model.Query[models.WebhookDelivery]().
		WhereEq("webhook_id", hook.ID).
		WhereEq("event_type", models.WebhookEventTest).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if failDelivery.ErrorMessage == nil || !strings.Contains(*failDelivery.ErrorMessage, "500") {
		t.Fatalf("expected 500 error detail recorded on failed webhook delivery, got %#v", failDelivery.ErrorMessage)
	}

	client.ActingAs(&owner).From("/settings/webhooks").Delete(fmt.Sprintf("/settings/webhooks/%d", hook.ID)).
		AssertRedirect("/settings/webhooks")
	client.AssertDatabaseMissing("webhooks", db.Values{"id": hook.ID})
}

func TestCustomDomainDeleteInvalidatesCacheAfterDelete(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	domain := client.Create(factories.CustomDomain.For("user", owner).State(factories.VerifiedDomain), func(d *models.CustomDomain) {
		d.Domain = "go.delete-cache.example"
	})
	client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "cached-brand"
		l.CustomDomainID = &domain.ID
	})

	// Prime cache
	client.WithHeader("Host", "go.delete-cache.example").WithoutRedirects().Get("/cached-brand").AssertFound()

	// Delete domain -> subsequent request with custom Host returns 404
	client.ActingAs(&owner).From("/settings/domains").Delete(fmt.Sprintf("/settings/domains/%d", domain.ID)).AssertRedirect("/settings/domains")
	client.WithHeader("Host", "go.delete-cache.example").Get("/cached-brand").AssertNotFound()
}

func TestAuthIPLoginThrottleAndGuestLinkClaim(t *testing.T) {
	client := tests.New(t)
	loginPassHash, err := hash.Make(client.Context(), "login-secret-123")
	if err != nil {
		t.Fatal(err)
	}
	owner := client.Create(factories.User, func(u *models.User) {
		u.Password = loginPassHash
	})

	// 1. Per-IP login throttle blocks >20 distinct wrong-email attempts from same IP
	for i := range 20 {
		client.WithIP("203.0.113.50").From("/login").Post("/login", url.Values{
			"email":    {fmt.Sprintf("attacker-%d@example.com", i)},
			"password": {"wrong-password"},
		}).AssertRedirect("/login").AssertInvalid("email")
	}
	client.WithIP("203.0.113.50").From("/login").Post("/login", url.Values{
		"email":    {"attacker-new@example.com"},
		"password": {"wrong-password"},
	}).AssertRedirect("/login").AssertInvalid("email")

	// 2. Guest link claiming on login
	client.From("/").Post("/shorten", url.Values{
		"original_url": {"https://example.org/claim-me"},
		"slug":         {"claim-on-login"},
	}).AssertRedirect("/")
	client.From("/login").Post("/login", url.Values{
		"email":    {owner.Email},
		"password": {"login-secret-123"},
	}).AssertRedirect("/dashboard")
	client.AssertDatabaseHas("links", db.Values{
		"slug":        "claim-on-login",
		"user_id":     owner.ID,
		"guest_token": nil,
	})
}
