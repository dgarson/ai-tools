package ports

import (
	"context"

	"github.com/cursor/stockwatch/internal/domain"
)

// MarketDataStreamer defines the contract for subscribing to live market data updates.
type MarketDataStreamer interface {
	Subscribe(ctx context.Context, symbols []string) (<-chan domain.MarketData, error)
}

