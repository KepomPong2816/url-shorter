package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func PruneExpiredLinks(ctx context.Context, olderThanDays int, dryRun bool) (int64, error) {
	if olderThanDays < 0 {
		olderThanDays = 0
	}

	cutoff := date.Now(ctx).AddDate(0, 0, -olderThanDays)

	if dryRun {
		count, err := db.Table("links").
			WhereNotNull("expires_at").
			WhereLt("expires_at", cutoff).
			Count(ctx)
		return int64(count), err
	}

	const chunkSize = 200
	var totalDeleted int64

	for {
		batch, err := model.Query[models.Link]().
			WhereNotNull("expires_at").
			WhereLt("expires_at", cutoff).
			OrderBy("id").
			Limit(chunkSize).
			Get(ctx)
		if err != nil {
			return totalDeleted, err
		}
		if len(batch) == 0 {
			break
		}

		ids := make([]int64, len(batch))
		slugs := make([]string, len(batch))
		for i, link := range batch {
			ids[i] = link.ID
			slugs[i] = link.Slug
		}

		deleted, err := db.Table("links").WhereIn("id", ids).Delete(ctx)
		if err != nil {
			return totalDeleted, err
		}

		InvalidateLinkCache(ctx, slugs...)
		totalDeleted += deleted

		if len(batch) < chunkSize {
			break
		}
	}

	return totalDeleted, nil
}
