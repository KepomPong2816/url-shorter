package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMaxClicksToLinksTable(ctx context.Context) error {
	return schema.Alter(ctx, "links", func(table *schema.Blueprint) {
		table.BigInteger("max_clicks").Unsigned().Nullable()
	})
}
