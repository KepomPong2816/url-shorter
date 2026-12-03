package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTargetIDToLinkClicksTable(ctx context.Context) error {
	return schema.Alter(ctx, "link_clicks", func(table *schema.Blueprint) {
		table.ForeignID("target_id").Nullable().References("link_targets").NullOnDelete()
		table.String("target_label").Length(100).Nullable()

		table.Index("link_id", "target_label", "clicked_at")
	})
}
