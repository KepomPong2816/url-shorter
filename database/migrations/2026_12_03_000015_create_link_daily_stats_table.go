package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLinkDailyStatsTable(ctx context.Context) error {
	return schema.Create(ctx, "link_daily_stats", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("link_id").Constrained().CascadeOnDelete()
		table.String("stat_date").Length(10)
		table.BigInteger("total_clicks").Unsigned().Default(0)
		table.BigInteger("human_clicks").Unsigned().Default(0)
		table.BigInteger("bot_clicks").Unsigned().Default(0)
		table.BigInteger("unique_visitors").Unsigned().Default(0)
		table.Timestamps()

		table.Unique("link_id", "stat_date")
		table.Index("stat_date")
	})
}
