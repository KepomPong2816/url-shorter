package models

import "time"

const (
	DeviceDesktop = "desktop"
	DeviceMobile  = "mobile"
	DeviceTablet  = "tablet"
	DeviceBot     = "bot"
	DeviceUnknown = "unknown"
)

const (
	SourceDirect   = "direct"
	SourceSearch   = "search"
	SourceSocial   = "social"
	SourceEmail    = "email"
	SourceReferral = "referral"
	SourceUTM      = "utm"
)

type LinkClick struct {
	ID            int64     `json:"id"`
	LinkID        int64     `json:"link_id"`
	TargetID      *int64    `json:"target_id"`
	TargetLabel   *string   `json:"target_label"`
	ClickedAt     time.Time `json:"clicked_at"`
	CountryCode   string    `json:"country_code" db:",default"`
	CountryName   string    `json:"country_name" db:",default"`
	City          *string   `json:"city"`
	IPHash        string    `json:"ip_hash"`
	RefererURL    *string   `json:"referer_url"`
	RefererHost   *string   `json:"referer_host"`
	TrafficSource string    `json:"traffic_source" db:",default"`
	UTMSource     *string   `json:"utm_source"`
	UTMMedium     *string   `json:"utm_medium"`
	UTMCampaign   *string   `json:"utm_campaign"`
	UserAgent     *string   `json:"user_agent"`
	DeviceType    string    `json:"device_type" db:",default"`
	Browser       string    `json:"browser" db:",default"`
	OS            string    `json:"os" db:",default"`
	IsBot         bool      `json:"is_bot" db:",default"`

	Link *Link `json:"link,omitzero" model:"belongs_to"`
}
