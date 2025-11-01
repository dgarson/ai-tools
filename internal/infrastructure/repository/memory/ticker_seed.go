package memory

import (
	"time"

	"github.com/cursor/stockwatch/internal/domain"
)

// DefaultTickerSeed returns a curated list of well-known tickers and associated stats.
func DefaultTickerSeed() ([]domain.Ticker, []domain.MarketStats) {
	tickers := []domain.Ticker{
		{
			Symbol:      "AAPL",
			Name:        "Apple Inc.",
			Sector:      "Technology",
			Industry:    "Consumer Electronics",
			Description: "Apple designs, manufactures, and markets smartphones, personal computers, tablets, wearables, and accessories worldwide.",
			IPODate:     mustParseDate("1980-12-12"),
		},
		{
			Symbol:      "MSFT",
			Name:        "Microsoft Corporation",
			Sector:      "Technology",
			Industry:    "Software?Infrastructure",
			Description: "Microsoft develops, licenses, and supports software products, services, devices, and solutions worldwide.",
			IPODate:     mustParseDate("1986-03-13"),
		},
		{
			Symbol:      "GOOGL",
			Name:        "Alphabet Inc.",
			Sector:      "Communication Services",
			Industry:    "Internet Content & Information",
			Description: "Alphabet provides online advertising services, cloud-based solutions, and hardware products globally through its subsidiaries.",
			IPODate:     mustParseDate("2004-08-19"),
		},
		{
			Symbol:      "AMZN",
			Name:        "Amazon.com, Inc.",
			Sector:      "Consumer Cyclical",
			Industry:    "Internet Retail",
			Description: "Amazon engages in the retail sale of consumer products and subscriptions through online and physical stores globally.",
			IPODate:     mustParseDate("1997-05-15"),
		},
		{
			Symbol:      "TSLA",
			Name:        "Tesla, Inc.",
			Sector:      "Consumer Cyclical",
			Industry:    "Auto Manufacturers",
			Description: "Tesla designs, develops, manufactures, leases, and sells electric vehicles and energy generation and storage systems.",
			IPODate:     mustParseDate("2010-06-29"),
		},
	}

	stats := []domain.MarketStats{
		{Symbol: "AAPL", MarketCap: 2.8e12, PERatio: 28.4, DividendYield: 0.005, Beta: 1.24},
		{Symbol: "MSFT", MarketCap: 2.6e12, PERatio: 32.7, DividendYield: 0.009, Beta: 0.93},
		{Symbol: "GOOGL", MarketCap: 1.8e12, PERatio: 24.1, DividendYield: 0.0, Beta: 1.05},
		{Symbol: "AMZN", MarketCap: 1.5e12, PERatio: 58.9, DividendYield: 0.0, Beta: 1.32},
		{Symbol: "TSLA", MarketCap: 0.85e12, PERatio: 71.3, DividendYield: 0.0, Beta: 1.98},
	}

	return tickers, stats
}

func mustParseDate(value string) time.Time {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		panic(err)
	}
	return t
}

