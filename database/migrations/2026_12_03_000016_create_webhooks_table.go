package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebhooksTable(ctx context.Context) error {
	return schema.Create(ctx, "webhooks", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.String("url").Length(2048)
		table.String("secret").Length(128)
		table.String("events").Length(255)
		table.Boolean("is_active").Default(true)
		table.Integer("last_status_code").Nullable()
		table.Timestamp("last_delivered_at").Nullable()
		table.String("last_error").Length(255).Nullable()
		table.Timestamps()

		table.Index("user_id", "is_active")
	})
}
