package factories

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/factory"

	"app/models"
)

var LinkClick = factory.New(func(fake *factory.Faker) models.LinkClick {
	sum := sha256.Sum256([]byte(fake.Unique().Word()))
	ua := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/130.0.0.0 Safari/537.36"

	return models.LinkClick{
		ClickedAt:     fake.Now(),
		CountryCode:   "LOCAL",
		CountryName:   "Localhost / Local Network",
		IPHash:        hex.EncodeToString(sum[:]),
		TrafficSource: models.SourceDirect,
		UserAgent:     &ua,
		DeviceType:    models.DeviceDesktop,
		Browser:       "Chrome",
		OS:            "Windows",
		IsBot:         false,
	}
})
