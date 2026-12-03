package rules

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/validation"
)

var reservedSlugs = []string{
	"api",
	"app",
	"assets",
	"auth",
	"build",
	"bulk",
	"campaigns",
	"dashboard",
	"docs",
	"domains",
	"email",
	"favicon.ico",
	"health",
	"home",
	"link",
	"links",
	"login",
	"logout",
	"qr",
	"register",
	"robots.txt",
	"settings",
	"shorten",
	"sitemap.xml",
	"static",
	"storage",
	"tags",
	"tokens",
	"unlock",
	"up",
	"verify",
	"visitors",
	"webhooks",
}

type NotReservedSlug struct{}

func (NotReservedSlug) Validate(_ context.Context, field validation.Field) error {
	slug := strings.ToLower(strings.TrimSpace(field.String()))
	if slug == "" {
		return nil
	}

	if slices.Contains(reservedSlugs, slug) {
		return field.Fail("This alias is reserved by the system and cannot be used.")
	}

	return nil
}
