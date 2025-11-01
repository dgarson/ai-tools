package ports

import (
	"context"

	"github.com/cursor/stockwatch/internal/domain"
)

// TickerRepository provides access to static ticker information and aggregated stats.
type TickerRepository interface {
	List(ctx context.Context) ([]domain.Ticker, error)
	Get(ctx context.Context, symbol string) (domain.Ticker, error)
	GetStats(ctx context.Context, symbol string) (domain.MarketStats, error)
}

