package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCampaignsTable(ctx context.Context) error {
	return schema.Create(ctx, "campaigns", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.String("slug").Length(100)
		table.String("description").Length(255).Nullable()
		table.String("color").Length(20).Default("indigo")
		table.Timestamps()

		table.Unique("user_id", "slug")
		table.Index("user_id")
	})
}
