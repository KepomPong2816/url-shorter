package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCustomDomainIDToLinksTable(ctx context.Context) error {
	return schema.Alter(ctx, "links", func(table *schema.Blueprint) {
		table.ForeignID("custom_domain_id").Nullable().Constrained().NullOnDelete()
		table.Index("custom_domain_id", "slug")
	})
}
