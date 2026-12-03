package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

func TestUsersCanRegisterAndClaimGuestLinks(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.From("/").Post("/shorten", url.Values{
		"original_url": {"https://laravel.com/docs"},
		"slug":         {"guest-claim"},
	}).AssertRedirect("/")

	client.Post("/register", url.Values{
		"name":                  {"Budi"},
		"email":                 {"budi@example.com"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
	}).AssertRedirect("/email/verify").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{
		"email":             "budi@example.com",
		"name":              "Budi",
		"email_verified_at": nil,
	})

	client.AssertDatabaseHas("links", db.Values{
		"slug":        "guest-claim",
		"guest_token": nil,
	})

	sent := emails.Sent[mails.VerifyEmail]()
	if len(sent) != 1 {
		t.Fatalf("sent %d verification emails, want 1", len(sent))
	}
	if !sent[0].HasTo("budi@example.com") {
		t.Fatalf("verification email not addressed to budi@example.com")
	}

	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatalf("parse verification URL: %v", err)
	}

	client.Get("/dashboard").AssertRedirect("/email/verify")
	client.Get(link.RequestURI()).AssertRedirect("/dashboard")
	client.Get("/dashboard").AssertOK()
}

func TestUsersCanLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	}).AssertRedirect("/login").AssertInvalid("email").AssertGuest()

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestGuestsAreRedirectedFromProtectedRoutes(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/links").AssertRedirect("/login")
}
