package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCampaignIDToLinksTable(ctx context.Context) error {
	return schema.Alter(ctx, "links", func(table *schema.Blueprint) {
		table.ForeignID("campaign_id").Nullable().Constrained().NullOnDelete()
		table.Index("user_id", "campaign_id")
	})
}
