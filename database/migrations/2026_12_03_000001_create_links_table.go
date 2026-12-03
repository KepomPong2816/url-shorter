package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLinksTable(ctx context.Context) error {
	return schema.Create(ctx, "links", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.String("guest_token").Length(64).Nullable().Index()
		table.String("slug").Length(64).Unique()
		table.Text("original_url")
		table.String("title").Length(255).Nullable()
		table.Boolean("is_custom_alias").Default(false)
		table.Boolean("is_active").Default(true)
		table.String("password_hash").Length(255).Nullable()
		table.Timestamp("expires_at").Nullable().Index()
		table.BigInteger("click_count").Unsigned().Default(0)
		table.Timestamp("last_clicked_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
}
