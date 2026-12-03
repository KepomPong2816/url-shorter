package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Webhook = factory.New(func(fake *factory.Faker) models.Webhook {
	return models.Webhook{
		Name:     fmt.Sprintf("Webhook %s", fake.Word()),
		URL:      "https://hooks.example.com/shortify",
		Secret:   fmt.Sprintf("whsec_%d", fake.Number(100000, 999999)),
		Events:   models.WebhookEventLinkCreated + "," + models.WebhookEventLinkClicked,
		IsActive: true,
	}
})
