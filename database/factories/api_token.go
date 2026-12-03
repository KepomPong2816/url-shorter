package factories

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var APIToken = factory.New(func(fake *factory.Faker) models.APIToken {
	raw := fmt.Sprintf("lrv_%s_%d", fake.Unique().Word(), fake.Number(1000, 9999))
	sum := sha256.Sum256([]byte(raw))
	prefix := raw
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}

	return models.APIToken{
		Name:        "Token " + fake.Word(),
		TokenHash:   hex.EncodeToString(sum[:]),
		TokenPrefix: prefix,
	}
})
