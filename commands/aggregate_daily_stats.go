package commands

import (
	"context"
	"errors"
	"flag"

	"go.laravel.com/console"

	"app/actions"
)

type AggregateDailyStats struct {
	days int
	all  bool
}

func (*AggregateDailyStats) Name() string { return "analytics:aggregate-daily" }
func (*AggregateDailyStats) Description() string {
	return "Aggregate raw link clicks into the link_daily_stats rollup table"
}

func (a *AggregateDailyStats) Flags(flags *flag.FlagSet) {
	flags.IntVar(&a.days, "days", 2, "Aggregate clicks from the last N UTC days")
	flags.BoolVar(&a.all, "all", false, "Aggregate all recorded clicks across all dates")
}

func (a *AggregateDailyStats) Run(ctx context.Context, c *console.Console) error {
	daysBack := a.days
	if a.all {
		daysBack = 0
	} else if daysBack <= 0 {
		return errors.New("--days must be greater than zero unless --all is specified")
	}

	count, err := actions.AggregateDailyStats(ctx, daysBack)
	if err != nil {
		return err
	}

	c.Successf("Aggregated %d daily link stat rows.", count)
	return nil
}
