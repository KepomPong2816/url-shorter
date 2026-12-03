package factories

import (
	"fmt"
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var Tag = factory.New(func(fake *factory.Faker) models.Tag {
	name := fmt.Sprintf("tag-%s-%d", fake.Unique().Word(), fake.Number(10, 999))
	if len(name) > 40 {
		name = name[:40]
	}

	return models.Tag{
		Name:  name,
		Slug:  strings.ToLower(name),
		Color: "slate",
	}
})
