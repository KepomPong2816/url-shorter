package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPruneExpiredLinksDeletesOnlyOldExpiredLinks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	now := date.Now(client.Context())

	oldExpiredAt := now.AddDate(0, 0, -45)
	recentExpiredAt := now.AddDate(0, 0, -5)
	futureAt := now.AddDate(0, 0, 10)

	oldExpired := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "old-expired"
		l.ExpiresAt = &oldExpiredAt
	})
	recentExpired := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "recent-expired"
		l.ExpiresAt = &recentExpiredAt
	})
	activeFuture := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "active-future"
		l.ExpiresAt = &futureAt
	})
	permanent := client.Create(factories.Link.For("user", user), func(l *models.Link) {
		l.Slug = "permanent-link"
		l.ExpiresAt = nil
	})

	// Dry run reports 1 candidate without deleting anything
	dryCount, err := actions.PruneExpiredLinks(client.Context(), 30, true)
	if err != nil {
		t.Fatal(err)
	}
	if dryCount != 1 {
		t.Fatalf("dry run count = %d, want 1", dryCount)
	}
	client.AssertDatabaseHas("links", db.Values{"id": oldExpired.ID})

	// Actual prune deletes only oldExpired
	deleted, err := actions.PruneExpiredLinks(client.Context(), 30, false)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 {
		t.Fatalf("deleted = %d, want 1", deleted)
	}

	client.AssertDatabaseMissing("links", db.Values{"id": oldExpired.ID})
	client.AssertDatabaseHas("links", db.Values{"id": recentExpired.ID})
	client.AssertDatabaseHas("links", db.Values{"id": activeFuture.ID})
	client.AssertDatabaseHas("links", db.Values{"id": permanent.ID})
	_ = time.Second
}
