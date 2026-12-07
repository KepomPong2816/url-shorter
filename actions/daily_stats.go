package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func AggregateDailyStats(ctx context.Context, daysBack int) (int, error) {
	now := date.Now(ctx).UTC()
	dayExpr := sqlTimeBucketExpr(ctx, "clicked_at", false)

	query := db.Table("link_clicks").
		Select("link_id").
		SelectRaw(dayExpr + " as stat_date").
		SelectRaw("count(*) as total_clicks").
		SelectRaw("sum(case when is_bot = false then 1 else 0 end) as human_clicks").
		SelectRaw("sum(case when is_bot = true then 1 else 0 end) as bot_clicks").
		SelectRaw("count(distinct case when is_bot = false and ip_hash <> '' then ip_hash end) as unique_visitors")

	if daysBack > 0 {
		since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(daysBack - 1))
		query = query.WhereGe("clicked_at", since)
	}

	type aggRow struct {
		LinkID         int64  `db:"link_id"`
		StatDate       string `db:"stat_date"`
		TotalClicks    int64  `db:"total_clicks"`
		HumanClicks    int64  `db:"human_clicks"`
		BotClicks      int64  `db:"bot_clicks"`
		UniqueVisitors int64  `db:"unique_visitors"`
	}

	rows, err := query.
		GroupBy("link_id", "stat_date").
		OrderBy("stat_date").
		OrderBy("link_id").
		Get[aggRow](ctx)
	if err != nil {
		return 0, err
	}

	if len(rows) == 0 {
		return 0, nil
	}

	const batchSize = 200
	updateCols := []string{"total_clicks", "human_clicks", "bot_clicks", "unique_visitors", "updated_at"}
	uniqueCols := []string{"link_id", "stat_date"}

	for start := 0; start < len(rows); start += batchSize {
		end := min(start+batchSize, len(rows))
		batch := make([]db.Values, 0, end-start)
		for _, r := range rows[start:end] {
			batch = append(batch, db.Values{
				"link_id":         r.LinkID,
				"stat_date":       r.StatDate,
				"total_clicks":    r.TotalClicks,
				"human_clicks":    r.HumanClicks,
				"bot_clicks":      r.BotClicks,
				"unique_visitors": r.UniqueVisitors,
				"created_at":      now,
				"updated_at":      now,
			})
		}
		if _, err := db.Table("link_daily_stats").Upsert(ctx, batch, uniqueCols, updateCols); err != nil {
			return 0, err
		}
	}

	return len(rows), nil
}

func GetLinkDailyStats(ctx context.Context, linkID int64, limit int) ([]models.LinkDailyStat, error) {
	if limit <= 0 {
		limit = 30
	}

	return model.Query[models.LinkDailyStat]().
		WhereEq("link_id", linkID).
		OrderByDesc("stat_date").
		Limit(limit).
		Get(ctx)
}
