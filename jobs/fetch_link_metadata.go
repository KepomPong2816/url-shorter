package jobs

import (
	"context"
	"log/slog"
	"strings"

	"go.laravel.com/queue"

	"app/actions"
	"app/models"
	"app/services"
)

type FetchLinkMetadata struct {
	LinkID int64 `json:"link_id"`
}

func (j FetchLinkMetadata) Handle(ctx context.Context) error {
	if _, err := actions.PopulateLinkMetadata(ctx, j.LinkID, false); err != nil {
		slog.DebugContext(ctx, "metadata fetch skipped or failed", "link_id", j.LinkID, "error", err)
	}

	return nil
}

func DispatchMetadataFetchIfNeeded(ctx context.Context, link models.Link) {
	if link.Title != nil && strings.TrimSpace(*link.Title) != "" {
		return
	}

	svc := services.From(ctx)
	if svc == nil || !svc.AutoFetchMetadata {
		return
	}

	_, _ = queue.Dispatch(ctx, FetchLinkMetadata{LinkID: link.ID})
}
