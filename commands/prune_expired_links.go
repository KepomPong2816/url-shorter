package commands

import (
	"context"
	"flag"

	"go.laravel.com/console"

	"app/actions"
)

type PruneExpiredLinks struct {
	days   int
	dryRun bool
}

func (*PruneExpiredLinks) Name() string { return "links:prune-expired" }
func (*PruneExpiredLinks) Description() string {
	return "Prune expired short links older than the given number of days"
}

func (p *PruneExpiredLinks) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.days, "days", 30, "Prune links that expired more than this many days ago")
	flags.BoolVar(&p.dryRun, "dry-run", false, "Count matching expired links without deleting them")
}

func (p *PruneExpiredLinks) Run(ctx context.Context, c *console.Console) error {
	count, err := actions.PruneExpiredLinks(ctx, p.days, p.dryRun)
	if err != nil {
		return err
	}

	if p.dryRun {
		c.Infof("Found %d expired links older than %d days (dry run).", count, p.days)
		return nil
	}

	c.Successf("Pruned %d expired links older than %d days.", count, p.days)
	return nil
}
