package domain

import "time"

// Watchlist represents a user-defined collection of ticker symbols to monitor.
type Watchlist struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Tickers     []string  `json:"tickers"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

