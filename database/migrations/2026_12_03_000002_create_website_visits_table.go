package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebsiteVisitsTable(ctx context.Context) error {
	return schema.Create(ctx, "website_visits", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("path").Length(255).Index()
		table.Char("country_code").Length(10).Default("UNKNOWN").Index()
		table.String("country_name").Length(100).Default("Unknown")
		table.Char("ip_hash").Length(64).Index()
		table.String("device_type").Length(20).Default("unknown")
		table.String("browser").Length(64).Default("Unknown")
		table.String("os").Length(64).Default("Unknown")
		table.String("referer_host").Length(255).Nullable()
		table.Boolean("is_bot").Default(false)
		table.Timestamp("visited_at").Index()

		table.Index("country_code", "visited_at")
		table.Index("visited_at", "ip_hash")
	})
}
