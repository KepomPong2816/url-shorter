package factories

import (
	"fmt"
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var Campaign = factory.New(func(fake *factory.Faker) models.Campaign {
	name := fmt.Sprintf("Campaign %s %d", fake.Word(), fake.Number(10, 999))
	slug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))

	return models.Campaign{
		Name:  name,
		Slug:  slug,
		Color: "indigo",
	}
})
