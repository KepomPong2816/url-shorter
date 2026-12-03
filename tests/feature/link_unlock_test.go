package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPasswordProtectedLinkRequiresUnlock(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	hashed, err := hash.Make(client.Context(), "rahasia123")
	if err != nil {
		t.Fatal(err)
	}

	client.Create(
		factories.Link.For("user", user).State(factories.WithPasswordHash(hashed)),
		func(l *models.Link) {
			l.Slug = "dokumen-privat"
			l.OriginalURL = "https://example.com/rahasia"
		},
	)

	client.Get("/dokumen-privat").AssertRedirect("/unlock/dokumen-privat")
	client.Get("/unlock/dokumen-privat").AssertOK().AssertInertia("Links/Unlock")

	client.From("/unlock/dokumen-privat").Post("/unlock/dokumen-privat", url.Values{
		"password": {"salah"},
	}).AssertRedirect("/unlock/dokumen-privat").AssertInvalid("password")

	client.From("/unlock/dokumen-privat").Post("/unlock/dokumen-privat", url.Values{
		"password": {"rahasia123"},
	}).AssertRedirect("https://example.com/rahasia")

	client.Get("/dokumen-privat").AssertRedirect("https://example.com/rahasia")
}
