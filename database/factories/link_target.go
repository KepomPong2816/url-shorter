package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var LinkTarget = factory.New(func(fake *factory.Faker) models.LinkTarget {
	return models.LinkTarget{
		RuleType:  models.RuleTypeSplit,
		Label:     "Variant " + fake.Word(),
		TargetURL: "https://example.com/variant",
		Weight:    50,
		Priority:  0,
		IsActive:  true,
	}
})
