package models

import "time"

type WebsiteVisit struct {
	ID          int64     `json:"id"`
	UserID      *int64    `json:"user_id"`
	Path        string    `json:"path"`
	CountryCode string    `json:"country_code"`
	CountryName string    `json:"country_name"`
	IPHash      string    `json:"ip_hash"`
	DeviceType  string    `json:"device_type"`
	Browser     string    `json:"browser"`
	OS          string    `json:"os"`
	RefererHost *string   `json:"referer_host"`
	IsBot       bool      `json:"is_bot"`
	VisitedAt   time.Time `json:"visited_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
