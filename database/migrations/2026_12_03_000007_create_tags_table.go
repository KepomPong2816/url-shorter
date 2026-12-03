package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsTable(ctx context.Context) error {
	return schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(50)
		table.String("slug").Length(60)
		table.String("color").Length(20).Default("slate")
		table.Timestamps()

		table.Unique("user_id", "slug")
		table.Index("user_id")
	})
}
