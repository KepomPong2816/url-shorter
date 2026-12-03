package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLinkTargetsTable(ctx context.Context) error {
	return schema.Create(ctx, "link_targets", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.ID()
		table.ForeignID("link_id").Constrained().CascadeOnDelete()
		table.String("rule_type").Length(20)
		table.String("match_value").Length(32).Nullable()
		table.String("label").Length(100)
		table.Text("target_url")
		table.Integer("weight").Unsigned().Default(100)
		table.Integer("priority").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("link_id", "rule_type", "is_active")
	})
}
