package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGeolocationToLinkClicksTable(ctx context.Context) error {
	return schema.Alter(ctx, "link_clicks", func(table *schema.Blueprint) {
		table.String("country_code").Length(10).Default("UNKNOWN")
		table.String("country_name").Length(100).Default("Unknown")
		table.String("city").Length(100).Nullable()

		table.Index("link_id", "country_code", "clicked_at")
		table.Index("link_id", "city")
	})
}
