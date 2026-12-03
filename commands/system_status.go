package commands

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/console"

	"app/actions"
	"app/services"
)

type SystemStatus struct{}

func (*SystemStatus) Name() string { return "system:status" }
func (*SystemStatus) Description() string {
	return "Display active cache, queue, session, and feature runtime status"
}

func (*SystemStatus) Run(ctx context.Context, c *console.Console) error {
	cfg := config.From(ctx)
	svc := services.From(ctx)

	probeKey := fmt.Sprintf("system:status:probe:%d", time.Now().UnixNano())
	probeStatus := "ok"
	if err := cache.Put(ctx, probeKey, "ok", 5*time.Second); err != nil {
		probeStatus = "error: " + err.Error()
	} else {
		val, found, err := cache.Get[string](ctx, probeKey)
		if err != nil || !found || val != "ok" {
			probeStatus = "readback failed"
		}
		_ = cache.Forget(ctx, probeKey)
	}

	c.Infof("App: %s (%s) — %s", cfg.App.Name, cfg.App.Env, cfg.App.URL)
	c.Infof("Cache store: %s (roundtrip: %s)", cfg.Cache.Store, probeStatus)
	c.Infof("Queue connection: %s | Session driver: %s", cfg.Queue.Default, cfg.Session.Driver)
	if svc != nil {
		c.Infof(
			"Security & Domains: auto_fetch_metadata=%t block_private_ips=%t cname_target=%s",
			svc.AutoFetchMetadata,
			svc.BlockPrivateIPs,
			actions.CNAMEVerificationTarget(ctx),
		)
	}

	return nil
}
