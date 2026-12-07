package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func HashAPIToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

func CreateAPIToken(ctx context.Context, userID int64, name string, expiresInDays *int) (models.APIToken, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return models.APIToken{}, "", fmt.Errorf("generate api token: %w", err)
	}

	plain := "lrv_" + hex.EncodeToString(buf)
	prefix := plain
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}

	var expiresAt *time.Time
	if expiresInDays != nil && *expiresInDays > 0 {
		t := date.Now(ctx).AddDate(0, 0, *expiresInDays)
		expiresAt = &t
	}

	token := models.APIToken{
		UserID:      userID,
		Name:        strings.TrimSpace(name),
		TokenHash:   HashAPIToken(plain),
		TokenPrefix: prefix,
		ExpiresAt:   expiresAt,
	}

	if err := model.Create(ctx, &token); err != nil {
		return models.APIToken{}, "", err
	}

	return token, plain, nil
}

func AuthenticateBearerToken(ctx context.Context, authHeader string) (*models.User, error) {
	trimmed := strings.TrimSpace(authHeader)
	if len(trimmed) < 8 || !strings.EqualFold(trimmed[:7], "Bearer ") {
		return nil, nil
	}

	plain := strings.TrimSpace(trimmed[7:])
	if plain == "" {
		return nil, nil
	}

	token, err := model.Query[models.APIToken]().
		WhereEq("token_hash", HashAPIToken(plain)).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	now := date.Now(ctx)
	if token.IsExpired(now) {
		return nil, nil
	}

	user, err := model.Find[models.User](ctx, token.UserID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	if user.EmailVerifiedAt == nil {
		return nil, nil
	}

	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) >= time.Minute {
		_, _ = db.Exec(ctx, "update api_tokens set last_used_at = ?, updated_at = ? where id = ?", now, now, token.ID)
	}

	return &user, nil
}
