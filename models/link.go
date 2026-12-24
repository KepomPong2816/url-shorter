package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Link struct {
	ID             int64      `json:"id"`
	UserID         *int64     `json:"user_id"`
	CampaignID     *int64     `json:"campaign_id"`
	CustomDomainID *int64     `json:"custom_domain_id"`
	GuestToken     *string    `json:"-"`
	Slug           string     `json:"slug"`
	OriginalURL    string     `json:"original_url"`
	Title          *string    `json:"title"`
	IsCustomAlias  bool       `json:"is_custom_alias" db:",default"`
	IsActive       bool       `json:"is_active"`
	PasswordHash   *string    `json:"-"`
	ExpiresAt      *time.Time `json:"expires_at"`
	MaxClicks      *int64     `json:"max_clicks"`
	ClickCount     int64      `json:"click_count" db:",default"`
	LastClickedAt  *time.Time `json:"last_clicked_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	User         *User         `json:"user,omitzero" model:"belongs_to"`
	Campaign     *Campaign     `json:"campaign,omitzero" model:"belongs_to"`
	CustomDomain *CustomDomain `json:"custom_domain,omitzero" model:"belongs_to"`
	Tags         []Tag         `json:"tags,omitzero" model:"belongs_to_many"`
	Targets      []LinkTarget  `json:"targets,omitzero" model:"has_many"`
	Clicks       []LinkClick   `json:"clicks,omitzero" model:"has_many"`
}

func (l Link) IsExpired(now time.Time) bool {
	return l.ExpiresAt != nil && !l.ExpiresAt.After(now)
}

func (l Link) IsClickLimitReached() bool {
	return l.MaxClicks != nil && *l.MaxClicks > 0 && l.ClickCount >= *l.MaxClicks
}

func (l Link) HasPassword() bool {
	return l.PasswordHash != nil && *l.PasswordHash != ""
}

func ViewLink(link *Link) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return ownsLink(user, link)
	}
}

func UpdateLink(link *Link) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return ownsLink(user, link)
	}
}

func DeleteLink(link *Link) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return ownsLink(user, link)
	}
}

func ownsLink(user *User, link *Link) error {
	if user == nil || link.UserID == nil || *link.UserID != user.ID {
		return auth.DenyAsNotFound()
	}

	return nil
}
