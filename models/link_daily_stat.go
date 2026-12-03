package models

import "time"

type LinkDailyStat struct {
	ID             int64     `json:"id"`
	LinkID         int64     `json:"link_id"`
	StatDate       string    `json:"stat_date"`
	TotalClicks    int64     `json:"total_clicks" db:",default"`
	HumanClicks    int64     `json:"human_clicks" db:",default"`
	BotClicks      int64     `json:"bot_clicks" db:",default"`
	UniqueVisitors int64     `json:"unique_visitors" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
