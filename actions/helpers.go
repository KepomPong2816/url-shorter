package actions

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
)

// TruncateRunes trims s to at most maxRunes Unicode code points without splitting UTF-8 sequences.
func TruncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}

	runes := []rune(s)
	return string(runes[:maxRunes])
}

// EscapeLike escapes SQL LIKE wildcards (%, _, !) using '!' as the cross-dialect escape char.
func EscapeLike(raw string) string {
	replacer := strings.NewReplacer(
		`!`, `!!`,
		`%`, `!%`,
		`_`, `!_`,
	)
	return replacer.Replace(raw)
}

func sqlTimeBucketExpr(ctx context.Context, column string, hourly bool) string {
	dialect := db.From(ctx).Dialect()

	switch dialect {
	case db.SQLite:
		if hourly {
			return fmt.Sprintf("strftime('%%Y-%%m-%%d %%H:00', %s)", column)
		}
		return fmt.Sprintf("strftime('%%Y-%%m-%%d', %s)", column)
	case db.Postgres:
		if hourly {
			return fmt.Sprintf("to_char(%s AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:00')", column)
		}
		return fmt.Sprintf("to_char(%s AT TIME ZONE 'UTC', 'YYYY-MM-DD')", column)
	default:
		if hourly {
			return fmt.Sprintf("date_format(%s, '%%Y-%%m-%%d %%H:00')", column)
		}
		return fmt.Sprintf("date_format(%s, '%%Y-%%m-%%d')", column)
	}
}
