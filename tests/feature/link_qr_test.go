package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestQRCodesCanBeGeneratedInSVGAndPNG(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	link := client.Create(factories.Link.For("user", owner), func(l *models.Link) {
		l.Slug = "qr-demo"
	})
	_ = client.Create(factories.Link.For("user", owner).State(factories.Inactive), func(l *models.Link) {
		l.Slug = "qr-off"
	})

	client.Get("/qr/qr-demo?format=svg&size=512").
		AssertOK().
		AssertHeader("Content-Type", "image/svg+xml; charset=utf-8").
		AssertSee("<svg")

	client.Get("/qr/qr-demo?format=png&size=256&download=1").
		AssertOK().
		AssertHeader("Content-Type", "image/png")

	client.Get("/qr/qr-off").AssertNotFound()

	client.ActingAs(&other).Get(fmt.Sprintf("/links/%d/qr", link.ID)).AssertNotFound()

	client.ActingAs(&owner).Get(fmt.Sprintf("/links/%d/qr?format=svg&download=1", link.ID)).
		AssertOK().
		AssertHeader("Content-Type", "image/svg+xml; charset=utf-8").
		AssertSee("<svg")
}
