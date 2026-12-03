package models

import "time"

const (
	RuleTypeDevice = "device"
	RuleTypeSplit  = "split"
)

const (
	MatchIOS     = "ios"
	MatchAndroid = "android"
	MatchDesktop = "desktop"
	MatchMobile  = "mobile"
	MatchTablet  = "tablet"
)

type LinkTarget struct {
	ID         int64     `json:"id"`
	LinkID     int64     `json:"link_id"`
	RuleType   string    `json:"rule_type"`
	MatchValue *string   `json:"match_value"`
	Label      string    `json:"label"`
	TargetURL  string    `json:"target_url"`
	Weight     int       `json:"weight" db:",default"`
	Priority   int       `json:"priority" db:",default"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Link *Link `json:"link,omitzero" model:"belongs_to"`
}
