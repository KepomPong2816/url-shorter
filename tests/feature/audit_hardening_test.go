package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestWebhookSecretIsMaskedInListResponses(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	_, token, err := actions.CreateAPIToken(client.Context(), owner.ID, "Webhook List Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	postRes := client.WithHeader("Authorization", "Bearer "+token).
		PostJSON("/api/v1/webhooks", map[string]any{
			"name":   "Masked Secret Hook",
			"url":    "https://hooks.example.com/masked",
			"events": []string{models.WebhookEventLinkCreated},
		}).
		AssertStatus(http.StatusCreated)

	if !strings.Contains(postRes.Body, "whsec_") || !strings.Contains(postRes.Body, `"secret_preview"`) {
		t.Fatalf("expected one-time secret and secret_preview in POST response, got %s", postRes.Body)
	}

	hook, err := model.Query[models.Webhook]().WhereEq("user_id", owner.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	listRes := client.WithHeader("Authorization", "Bearer "+token).
		Get("/api/v1/webhooks").
		AssertOK().
		AssertJSONPath("data.0.secret_preview", hook.SecretPreview())

	if strings.Contains(listRes.Body, hook.Secret) {
		t.Fatalf("plaintext webhook secret leaked in list API response: %s", listRes.Body)
	}
}

func TestAPITokenRejectsUnverifiedEmailUsers(t *testing.T) {
	client := tests.New(t)
	unverified := client.Create(factories.User.State(factories.Unverified))
	_, token, err := actions.CreateAPIToken(client.Context(), unverified.ID, "Unverified Key", nil)
	if err != nil {
		t.Fatal(err)
	}

	client.WithHeader("Authorization", "Bearer "+token).
		Get("/api/v1/links").
		AssertStatus(http.StatusUnauthorized)
}

func TestQRCodeEncodesBrandedCustomDomainAndBlocksExhaustedPublicQR(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	domain := client.Create(factories.CustomDomain.For("user", owner).State(factories.VerifiedDomain), func(d *models.CustomDomain) {
		d.Domain = "go.mybrand.com"
	})

	domainLink := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "qr-brand"
		l.CustomDomainID = &domain.ID
	})

	expectedSVG, err := actions.GenerateQRSVG("https://go.mybrand.com/qr-brand", 512)
	if err != nil {
		t.Fatal(err)
	}

	ownerQR := client.ActingAs(&owner).
		Get(fmt.Sprintf("/links/%d/qr?format=svg&size=512", domainLink.ID)).
		AssertOK()
	if ownerQR.Body != expectedSVG {
		t.Fatalf("owner QR did not encode branded custom domain URL")
	}

	publicQR := client.WithHeader("Host", "go.mybrand.com").
		Get("/qr/qr-brand?format=svg&size=512").
		AssertOK()
	if publicQR.Body != expectedSVG {
		t.Fatalf("public QR did not encode branded custom domain URL")
	}

	// Unmatched custom host cannot generate public QR
	client.WithHeader("Host", "other.mybrand.com").
		Get("/qr/qr-brand").
		AssertNotFound()

	// Exhausted click limit link returns 404 on public QR endpoint
	limitOne := int64(1)
	client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "qr-exhausted"
		l.MaxClicks = &limitOne
		l.ClickCount = 1
	})
	client.Get("/qr/qr-exhausted").AssertNotFound()
}

func TestAtomicMaxClicksPreventsOvershootUnderAsyncQueue(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	owner := client.Create(factories.User)
	limitOne := int64(1)
	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "atomic-limit"
		l.OriginalURL = "https://example.com/atomic"
		l.MaxClicks = &limitOne
		l.ClickCount = 0
	})

	// First click atomically reserves slot 1/1 even before RecordClick job runs
	client.WithoutRedirects().Get("/atomic-limit").AssertFound()
	queued.AssertPushedTimes[jobs.RecordClick](1)

	client.AssertDatabaseHas("links", db.Values{
		"id":          link.ID,
		"click_count": 1,
	})

	// Second click is rejected immediately before RecordClick runs
	client.WithoutRedirects().
		Get("/atomic-limit").
		AssertStatus(http.StatusGone).
		AssertInertia("Links/Inactive").
		AssertProp("reason", "limit_reached")
	queued.AssertPushedTimes[jobs.RecordClick](1)
}

func TestRegistrationHandlesMailDeliveryFailureGracefully(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"MAIL_MAILER":        "mailtrap",
		"MAILTRAP_API_TOKEN": "",
	}))

	res := client.From("/register").Post("/register", url.Values{
		"name":                  {"Mail Failure User"},
		"email":                 {"mailfail@example.com"},
		"password":              {"secret123"},
		"password_confirmation": {"secret123"},
	}).AssertRedirect("/email/verify")

	flashErr := res.Flash[string]("error")
	if !strings.Contains(flashErr, "verification email") {
		t.Fatalf("expected flash error message when mail delivery fails cleanly, got %q", flashErr)
	}

	client.AssertDatabaseHas("users", db.Values{
		"email": "mailfail@example.com",
	})
}

func TestDashboardExcludesExhaustedLinksAndHidesGlobalVisitsFromRegularUsers(t *testing.T) {
	client := tests.New(t)
	regularUser := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))

	limitTwo := int64(2)
	client.Create(factories.Link.For("user", regularUser), func(l *models.Link) {
		l.Slug = "dash-active"
	})
	client.Create(factories.Link.For("user", regularUser), func(l *models.Link) {
		l.Slug = "dash-exhausted"
		l.MaxClicks = &limitTwo
		l.ClickCount = 2
	})

	client.ActingAs(&regularUser).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertProp("summary.totalLinks", 2).
		AssertProp("summary.activeLinks", 1).
		AssertProp("visitOverview", nil)

	adminRes := client.ActingAs(&admin).
		Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard/Index")
	if strings.Contains(adminRes.Body, `"visitOverview":null`) {
		t.Fatalf("expected non-null visitOverview for admin user")
	}
}

func TestFrameworkV030AuthenticatableAndCSRFBehavior(t *testing.T) {
	now := time.Now().UTC()
	rem := "remember-token-xyz"
	verifiedUser := models.User{
		ID:              42,
		Email:           "v030@example.com",
		Password:        "hashed-pw",
		RememberToken:   &rem,
		EmailVerifiedAt: &now,
	}
	if verifiedUser.AuthIdentifier() != "42" || verifiedUser.AuthPassword() != "hashed-pw" || verifiedUser.AuthRememberToken() != "remember-token-xyz" {
		t.Fatalf("unexpected Authenticatable values: %q %q %q", verifiedUser.AuthIdentifier(), verifiedUser.AuthPassword(), verifiedUser.AuthRememberToken())
	}
	if !verifiedUser.HasVerifiedEmail() || verifiedUser.EmailForVerification() != "v030@example.com" {
		t.Fatalf("unexpected MustVerifyEmail values on verified user")
	}

	unverifiedUser := models.User{ID: 7, Email: "pending@example.com"}
	if unverifiedUser.AuthRememberToken() != "" || unverifiedUser.HasVerifiedEmail() {
		t.Fatalf("unexpected nil-token or unverified values")
	}

	client := tests.New(t)
	// Non-Inertia CSRF mismatch returns 403 + X-CSRF-Error: token-mismatch
	client.WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("X-CSRF-TOKEN", "mismatched-token").
		Post("/shorten", url.Values{"original_url": {"https://example.com/csrf-check"}}).
		AssertForbidden().
		AssertHeader("X-CSRF-Error", "token-mismatch")

	// Inertia CSRF mismatch returns 303 See Other back with status flash via bootstrap.renderError
	client.From("/links").
		WithoutRedirects().
		WithHeader("Sec-Fetch-Site", "cross-site").
		WithHeader("X-Inertia", "true").
		WithHeader("X-CSRF-TOKEN", "mismatched-token").
		Post("/shorten", url.Values{"original_url": {"https://example.com/csrf-check"}}).
		AssertStatus(http.StatusSeeOther).
		AssertRedirect("/links").
		AssertSessionHas("status", "The page expired. Please try again.")

	// Non-CSRF 403 (authorization denial) on Inertia request stays 403 without redirecting
	regularUser := client.Create(factories.User)
	dash := client.ActingAs(&regularUser).Get("/dashboard").AssertOK()
	inertiaVersion := ""
	if _, after, ok := strings.Cut(dash.Body, `"version":"`); ok {
		if ver, _, ok := strings.Cut(after, `"`); ok {
			inertiaVersion = ver
		}
	}
	if inertiaVersion == "" {
		t.Fatalf("expected Inertia asset version in dashboard response")
	}

	client.ActingAs(&regularUser).
		WithoutRedirects().
		WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", inertiaVersion).
		Get("/visitors").
		AssertForbidden().
		AssertHeaderMissing("X-CSRF-Error")
}

func TestTrustedProxiesHonorsForwardedHeadersWhenConfigured(t *testing.T) {
	defaultClient := tests.New(t)
	queuetest.New(defaultClient)

	loopbackRes := defaultClient.
		WithIP("127.0.0.1").
		WithHeader("Host", "url-shorter.indratama.xyz").
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Forwarded-For", "203.0.113.42").
		Get("/").
		AssertOK()
	if !loopbackRes.Request.IsSecure() {
		t.Fatalf("expected loopback reverse-proxy request to be detected as HTTPS by default")
	}
	if got := loopbackRes.Request.IP(); got != "203.0.113.42" {
		t.Fatalf("expected forwarded client IP 203.0.113.42 from loopback proxy, got %q", got)
	}

	defaultClient.
		WithoutRedirects().
		WithIP("127.0.0.1").
		WithHeader("X-Forwarded-Host", "url-shorter.indratama.xyz").
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Forwarded-For", "203.0.113.42").
		Post("/shorten", url.Values{"original_url": {"https://example.com/proxy-https"}}).
		AssertFound().
		AssertRedirect("https://url-shorter.indratama.xyz")

	remotePeerRes := defaultClient.
		WithIP("198.51.100.10").
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Forwarded-For", "203.0.113.42").
		Get("/").
		AssertOK()
	if remotePeerRes.Request.IsSecure() {
		t.Fatalf("expected X-Forwarded-Proto to be ignored from non-loopback peer by default")
	}
	if got := remotePeerRes.Request.IP(); got == "203.0.113.42" {
		t.Fatalf("expected X-Forwarded-For to be ignored from non-loopback peer by default, got %q", got)
	}

	disabledClient := tests.New(t, laraveltest.Env(map[string]string{
		"TRUSTED_PROXIES": "none",
	}))
	disabledRes := disabledClient.
		WithIP("127.0.0.1").
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Forwarded-For", "203.0.113.42").
		Get("/").
		AssertOK()
	if disabledRes.Request.IsSecure() {
		t.Fatalf("expected X-Forwarded-Proto to be ignored when TRUSTED_PROXIES=none")
	}
	if got := disabledRes.Request.IP(); got == "203.0.113.42" {
		t.Fatalf("expected X-Forwarded-For to be ignored when TRUSTED_PROXIES=none, got %q", got)
	}

	trustedClient := tests.New(t, laraveltest.Env(map[string]string{
		"TRUSTED_PROXIES": "*",
	}))
	trustedRes := trustedClient.
		WithHeader("X-Forwarded-Proto", "https").
		WithHeader("X-Forwarded-For", "203.0.113.42").
		Get("/").
		AssertOK()
	if !trustedRes.Request.IsSecure() {
		t.Fatalf("expected request to be detected as HTTPS when TRUSTED_PROXIES=*")
	}
	if got := trustedRes.Request.IP(); got != "203.0.113.42" {
		t.Fatalf("expected forwarded client IP 203.0.113.42, got %q", got)
	}
}
