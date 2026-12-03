package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var CustomDomain = factory.New(func(fake *factory.Faker) models.CustomDomain {
	return models.CustomDomain{
		Domain:            fmt.Sprintf("go-%s-%d.example.com", fake.Unique().Word(), fake.Number(10, 99)),
		VerificationToken: fmt.Sprintf("shortify-verify=%08x", fake.Number(100000, 999999)),
		Status:            models.DomainStatusPending,
		IsActive:          true,
	}
})

func VerifiedDomain(fake *factory.Faker, domain *models.CustomDomain) {
	now := fake.Now()
	domain.Status = models.DomainStatusVerified
	domain.VerifiedAt = &now
	domain.LastCheckedAt = &now
	domain.LastError = nil
}
