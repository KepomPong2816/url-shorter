package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLinkClicksTable(ctx context.Context) error {
	return schema.Create(ctx, "link_clicks", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("link_id").Constrained().CascadeOnDelete()
		table.Timestamp("clicked_at")
		table.String("ip_hash").Length(64)
		table.Text("referer_url").Nullable()
		table.String("referer_host").Length(255).Nullable()
		table.String("traffic_source").Length(32).Default("direct")
		table.String("utm_source").Length(100).Nullable()
		table.String("utm_medium").Length(100).Nullable()
		table.String("utm_campaign").Length(100).Nullable()
		table.Text("user_agent").Nullable()
		table.String("device_type").Length(20).Default("unknown")
		table.String("browser").Length(64).Default("Unknown")
		table.String("os").Length(64).Default("Unknown")
		table.Boolean("is_bot").Default(false)

		table.Index("link_id", "clicked_at")
		table.Index("link_id", "is_bot", "clicked_at")
		table.Index("link_id", "device_type", "clicked_at")
		table.Index("link_id", "traffic_source", "clicked_at")
		table.Index("link_id", "referer_host")
		table.Index("link_id", "ip_hash", "clicked_at")
	})
}
