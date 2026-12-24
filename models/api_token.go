package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type APIToken struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Name        string     `json:"name"`
	TokenHash   string     `json:"-"`
	TokenPrefix string     `json:"token_prefix"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (t APIToken) IsExpired(now time.Time) bool {
	return t.ExpiresAt != nil && !t.ExpiresAt.After(now)
}

func DeleteAPIToken(token *APIToken) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user == nil || token.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
