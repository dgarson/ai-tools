package ports

import (
	"context"

	"github.com/cursor/stockwatch/internal/domain"
)

// WatchlistRepository defines the persistence contract for managing watchlists.
type WatchlistRepository interface {
	Create(ctx context.Context, watchlist domain.Watchlist) (domain.Watchlist, error)
	Get(ctx context.Context, id string) (domain.Watchlist, error)
	Update(ctx context.Context, watchlist domain.Watchlist) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]domain.Watchlist, error)
}

