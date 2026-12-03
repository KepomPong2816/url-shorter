package factories

import (
	"fmt"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Link = factory.New(func(fake *factory.Faker) models.Link {
	slug := fmt.Sprintf("lnk-%s-%d", fake.Unique().Word(), fake.Number(100, 999))
	if len(slug) > 40 {
		slug = slug[:40]
	}

	return models.Link{
		Slug:        slug,
		OriginalURL: "https://example.com/articles/" + slug,
		IsActive:    true,
	}
})

func Inactive(_ *factory.Faker, link *models.Link) {
	link.IsActive = false
}

func Expired(fake *factory.Faker, link *models.Link) {
	expired := fake.Now().Add(-24 * time.Hour)
	link.ExpiresAt = &expired
}

func GuestLink(token string) func(*factory.Faker, *models.Link) {
	return func(_ *factory.Faker, link *models.Link) {
		link.UserID = nil
		link.GuestToken = &token
	}
}

func WithPasswordHash(passwordHash string) func(*factory.Faker, *models.Link) {
	return func(_ *factory.Faker, link *models.Link) {
		link.PasswordHash = &passwordHash
	}
}
