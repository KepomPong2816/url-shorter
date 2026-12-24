package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

const (
	DomainStatusPending  = "pending"
	DomainStatusVerified = "verified"
	DomainStatusFailed   = "failed"
)

type CustomDomain struct {
	ID                int64      `json:"id"`
	UserID            int64      `json:"user_id"`
	Domain            string     `json:"domain"`
	VerificationToken string     `json:"verification_token"`
	Status            string     `json:"status" db:",default"`
	VerifiedAt        *time.Time `json:"verified_at"`
	LastCheckedAt     *time.Time `json:"last_checked_at"`
	LastError         *string    `json:"last_error"`
	IsActive          bool       `json:"is_active" db:",default"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (d CustomDomain) IsVerified() bool {
	return d.Status == DomainStatusVerified
}

func ManageCustomDomain(domain *CustomDomain) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user == nil || domain.UserID != user.ID {
			return auth.DenyAsNotFound()
		}
		return nil
	}
}
