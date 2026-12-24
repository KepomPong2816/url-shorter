package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Tag struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Color     string    `json:"color" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	LinksCount int    `json:"links_count" model:"count"`
	User       *User  `json:"user,omitzero" model:"belongs_to"`
	Links      []Link `json:"links,omitzero" model:"belongs_to_many"`
}

func ManageTag(tag *Tag) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user == nil || tag.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
