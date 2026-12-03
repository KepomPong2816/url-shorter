package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("links:prune-expired --days=30").DailyAt("02:00")
	s.Command("analytics:aggregate-daily --days=2").Hourly()
}
