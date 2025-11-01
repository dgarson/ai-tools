package domain

import "time"

// Ticker represents static information about a stock ticker symbol.
type Ticker struct {
	Symbol      string    `json:"symbol"`
	Name        string    `json:"name"`
	Sector      string    `json:"sector"`
	Industry    string    `json:"industry"`
	Description string    `json:"description"`
	IPODate     time.Time `json:"ipoDate"`
}

// MarketStats encapsulates aggregated performance metrics for a ticker symbol.
type MarketStats struct {
	Symbol        string  `json:"symbol"`
	MarketCap     float64 `json:"marketCap"`
	PERatio       float64 `json:"peRatio"`
	DividendYield float64 `json:"dividendYield"`
	Beta          float64 `json:"beta"`
}

