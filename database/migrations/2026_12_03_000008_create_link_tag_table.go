package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLinkTagTable(ctx context.Context) error {
	return schema.Create(ctx, "link_tag", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ForeignID("link_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()

		table.Unique("link_id", "tag_id")
	})
}
