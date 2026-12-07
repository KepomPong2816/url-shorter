package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func updateCustomDomainsUniqueness(ctx context.Context) error {
	return schema.Alter(ctx, "custom_domains", func(table *schema.Blueprint) {
		table.DropUnique("custom_domains_domain_unique")
		table.Unique("user_id", "domain")
		table.Index("domain", "status")
	})
}
