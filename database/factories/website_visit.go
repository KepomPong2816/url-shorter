package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var WebsiteVisit = factory.New(func(fake *factory.Faker) models.WebsiteVisit {
	return models.WebsiteVisit{
		Path:        "/",
		CountryCode: "ID",
		CountryName: "Indonesia",
		IPHash:      fake.Unique().Alphanumeric(64),
		DeviceType:  "desktop",
		Browser:     "Chrome",
		OS:          "Windows",
		IsBot:       false,
		VisitedAt:   fake.Now(),
	}
})
