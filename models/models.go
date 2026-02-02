package models

import "time"

// Filter represents search filter settings
type Filter struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	URL      string   `json:"url"`
	Keywords []string `json:"keywords"`
	// (previously) IgnoreKeywords removed — filters only use Keywords now
	Location string `json:"location"`
	MaxPages int    `json:"max_pages"`
	// RefreshTime is how often filter should be refreshed, in minutes
	RefreshTime int `json:"refresh_time"`
	// RefreshedAt is the last time the filter was checked
	RefreshedAt time.Time `json:"refreshed_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Ad represents an ad from OLX
type Ad struct {
	ID         int       `json:"id"`
	FilterID   int       `json:"filter_id"`
	ExternalID string    `json:"external_id"`
	Title      string    `json:"title"`
	Price      int       `json:"price"`
	Location   string    `json:"location"`
	URL        string    `json:"url"`
	ParsedAt   time.Time `json:"parsed_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
