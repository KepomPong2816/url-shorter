package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestUnverifiedUsersMustVerifyEmailBeforeAccessingApp(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/email/verify")
	client.ActingAs(&user).Get("/links").AssertRedirect("/email/verify")
	client.ActingAs(&user).Get("/visitors").AssertRedirect("/email/verify")
	client.ActingAs(&user).Get("/email/verify").AssertOK().AssertProp("email", user.Email)
}

func TestUsersCanResendAndVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).
		From("/email/verify").
		Post("/email/verification-notification", nil).
		AssertRedirect("/email/verify")

	sent := emails.Sent[mails.VerifyEmail]()
	if len(sent) != 1 {
		t.Fatalf("sent %d verification emails, want 1", len(sent))
	}
	if !sent[0].HasTo(user.Email) || !strings.Contains(sent[0].Text, sent[0].Mailable.URL) {
		t.Fatalf("unexpected verification email payload: to=%v text=%q", sent[0].To, sent[0].Text)
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("parse verification URL: %v", err)
	}

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard")

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatalf("reload user: %v", err)
	}
	if fresh.EmailVerifiedAt == nil {
		t.Fatalf("expected email_verified_at to be populated")
	}

	client.ActingAs(&fresh).Get("/email/verify").AssertRedirect("/dashboard")
	client.ActingAs(&fresh).Get("/dashboard").AssertOK()
}

func TestInvalidOrExpiredVerificationLinkRedirectsToNotice(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Post("/email/verification-notification", nil).AssertRedirect("/email/verify")

	sent := emails.Sent[mails.VerifyEmail]()
	if len(sent) != 1 {
		t.Fatalf("sent %d verification emails, want 1", len(sent))
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("parse verification URL: %v", err)
	}

	// Wrong user clicking the link is rejected cleanly.
	client.ActingAs(&other).Get(link.RequestURI()).AssertRedirect("/email/verify")

	// Tampered signature is rejected cleanly.
	client.ActingAs(&user).Get(link.RequestURI() + "tamper").AssertRedirect("/email/verify")

	// Expired link (beyond 60 minutes) is rejected cleanly.
	client.Travel(61 * time.Minute)
	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/email/verify")

	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatalf("reload user: %v", err)
	}
	if fresh.EmailVerifiedAt != nil {
		t.Fatalf("expected user to remain unverified")
	}
}
