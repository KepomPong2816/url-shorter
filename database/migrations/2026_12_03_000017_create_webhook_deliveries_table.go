package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebhookDeliveriesTable(ctx context.Context) error {
	return schema.Create(ctx, "webhook_deliveries", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("webhook_id").Constrained().CascadeOnDelete()
		table.String("event_type").Length(64)
		table.Text("payload")
		table.Integer("status_code").Nullable()
		table.String("response_excerpt").Length(500).Nullable()
		table.Integer("duration_ms").Default(0)
		table.Boolean("succeeded").Default(false)
		table.String("error_message").Length(255).Nullable()
		table.Timestamp("delivered_at").Index()

		table.Index("webhook_id", "delivered_at")
	})
}
