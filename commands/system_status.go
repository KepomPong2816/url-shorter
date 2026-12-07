package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"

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

	dbStatus := "ok"
	var probeErr error
	if val, err := db.SelectOne[int](ctx, "select 1"); err != nil || val != 1 {
		if err != nil {
			dbStatus = "error: " + err.Error()
			probeErr = fmt.Errorf("database probe failed: %w", err)
		} else {
			dbStatus = "readback failed"
			probeErr = errors.New("database probe returned unexpected result")
		}
	}

	probeKey := fmt.Sprintf("system:status:probe:%d", time.Now().UnixNano())
	probeStatus := "ok"
	if err := cache.Put(ctx, probeKey, "ok", 5*time.Second); err != nil {
		probeStatus = "error: " + err.Error()
		probeErr = errors.Join(probeErr, fmt.Errorf("cache probe write failed: %w", err))
	} else {
		val, found, err := cache.Get[string](ctx, probeKey)
		if err != nil || !found || val != "ok" {
			probeStatus = "readback failed"
			probeErr = errors.Join(probeErr, errors.New("cache probe readback failed"))
		}
		_ = cache.Forget(ctx, probeKey)
	}

	c.Infof("App: %s (%s) — %s", cfg.App.Name, cfg.App.Env, cfg.App.URL)
	c.Infof("Database: %s", dbStatus)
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

	return probeErr
}
