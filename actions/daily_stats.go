package actions

import (
	"context"
	"fmt"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func AggregateDailyStats(ctx context.Context, daysBack int) (int, error) {
	query := db.Table("link_clicks").
		Select("link_id", "clicked_at", "ip_hash", "is_bot")

	if daysBack > 0 {
		now := date.Now(ctx).UTC()
		since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(daysBack - 1))
		query = query.WhereGe("clicked_at", since)
	}

	type clickRow struct {
		LinkID    int64     `db:"link_id"`
		ClickedAt time.Time `db:"clicked_at"`
		IPHash    string    `db:"ip_hash"`
		IsBot     bool      `db:"is_bot"`
	}

	rows, err := query.Get[clickRow](ctx)
	if err != nil {
		return 0, err
	}

	type bucketKey struct {
		linkID int64
		date   string
	}
	type bucketAgg struct {
		total  int64
		human  int64
		bot    int64
		unique map[string]struct{}
	}

	buckets := make(map[bucketKey]*bucketAgg)
	for _, row := range rows {
		statDate := row.ClickedAt.UTC().Format("2006-01-02")
		key := bucketKey{linkID: row.LinkID, date: statDate}
		agg, exists := buckets[key]
		if !exists {
			agg = &bucketAgg{unique: make(map[string]struct{})}
			buckets[key] = agg
		}

		agg.total++
		if row.IsBot {
			agg.bot++
		} else {
			agg.human++
			if row.IPHash != "" {
				agg.unique[row.IPHash] = struct{}{}
			}
		}
	}

	keys := make([]bucketKey, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].date != keys[j].date {
			return keys[i].date < keys[j].date
		}
		return keys[i].linkID < keys[j].linkID
	})

	upserted := 0
	for _, key := range keys {
		agg := buckets[key]
		existing, findErr := model.Query[models.LinkDailyStat]().
			WhereEq("link_id", key.linkID).
			WhereEq("stat_date", key.date).
			First(ctx)
		if findErr != nil && !db.IsNotFound(findErr) {
			return upserted, fmt.Errorf("lookup link_daily_stats (%d, %s): %w", key.linkID, key.date, findErr)
		}

		if db.IsNotFound(findErr) {
			stat := models.LinkDailyStat{
				LinkID:         key.linkID,
				StatDate:       key.date,
				TotalClicks:    agg.total,
				HumanClicks:    agg.human,
				BotClicks:      agg.bot,
				UniqueVisitors: int64(len(agg.unique)),
			}
			if err := model.Create(ctx, &stat); err != nil {
				return upserted, err
			}
		} else {
			if err := model.Update(ctx, &existing, db.Values{
				"total_clicks":    agg.total,
				"human_clicks":    agg.human,
				"bot_clicks":      agg.bot,
				"unique_visitors": int64(len(agg.unique)),
			}); err != nil {
				return upserted, err
			}
		}
		upserted++
	}

	return upserted, nil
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
