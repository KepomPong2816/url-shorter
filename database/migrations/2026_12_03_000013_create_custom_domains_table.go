package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomDomainsTable(ctx context.Context) error {
	return schema.Create(ctx, "custom_domains", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("domain").Length(255).Unique()
		table.String("verification_token").Length(64)
		table.String("status").Length(20).Default("pending")
		table.Timestamp("verified_at").Nullable()
		table.Timestamp("last_checked_at").Nullable()
		table.String("last_error").Length(255).Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("user_id", "status")
	})
}
