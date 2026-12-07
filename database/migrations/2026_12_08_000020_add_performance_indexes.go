package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPerformanceIndexes(ctx context.Context) error {
	if err := schema.Alter(ctx, "link_clicks", func(table *schema.Blueprint) {
		table.Index("clicked_at")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "website_visits", func(table *schema.Blueprint) {
		table.Index("is_bot", "visited_at")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "links", func(table *schema.Blueprint) {
		table.Index("user_id", "click_count")
		table.Index("user_id", "is_active")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "link_tag", func(table *schema.Blueprint) {
		table.Index("tag_id")
	})
}
