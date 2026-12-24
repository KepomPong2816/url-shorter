package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Campaign struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	Color       string    `json:"color" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	LinksCount int    `json:"links_count" model:"count"`
	User       *User  `json:"user,omitzero" model:"belongs_to"`
	Links      []Link `json:"links,omitzero" model:"has_many"`
}

func ManageCampaign(campaign *Campaign) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user == nil || campaign.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
