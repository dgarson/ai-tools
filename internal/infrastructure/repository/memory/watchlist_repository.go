package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/cursor/stockwatch/internal/domain"
	"github.com/cursor/stockwatch/internal/ports"
)

// WatchlistRepository provides an in-memory implementation of the WatchlistRepository port.
type WatchlistRepository struct {
	mu         sync.RWMutex
	watchlists map[string]domain.Watchlist
}

// NewWatchlistRepository creates a new in-memory repository for watchlists.
func NewWatchlistRepository() *WatchlistRepository {
	return &WatchlistRepository{
		watchlists: make(map[string]domain.Watchlist),
	}
}

// Create stores a new watchlist.
func (r *WatchlistRepository) Create(_ context.Context, watchlist domain.Watchlist) (domain.Watchlist, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.watchlists[watchlist.ID]; exists {
		return domain.Watchlist{}, fmt.Errorf("watchlist %s already exists", watchlist.ID)
	}

	r.watchlists[watchlist.ID] = cloneWatchlist(watchlist)
	return cloneWatchlist(watchlist), nil
}

// Get retrieves a watchlist by identifier.
func (r *WatchlistRepository) Get(_ context.Context, id string) (domain.Watchlist, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	watchlist, ok := r.watchlists[id]
	if !ok {
		return domain.Watchlist{}, ports.ErrWatchlistNotFound
	}

	return cloneWatchlist(watchlist), nil
}

// Update replaces an existing watchlist.
func (r *WatchlistRepository) Update(_ context.Context, watchlist domain.Watchlist) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.watchlists[watchlist.ID]; !ok {
		return ports.ErrWatchlistNotFound
	}

	r.watchlists[watchlist.ID] = cloneWatchlist(watchlist)
	return nil
}

// Delete removes a watchlist by identifier.
func (r *WatchlistRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.watchlists[id]; !ok {
		return ports.ErrWatchlistNotFound
	}

	delete(r.watchlists, id)
	return nil
}

// List returns all watchlists.
func (r *WatchlistRepository) List(_ context.Context) ([]domain.Watchlist, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.watchlists) == 0 {
		return []domain.Watchlist{}, nil
	}

	result := make([]domain.Watchlist, 0, len(r.watchlists))
	for _, watchlist := range r.watchlists {
		result = append(result, cloneWatchlist(watchlist))
	}

	return result, nil
}

func cloneWatchlist(w domain.Watchlist) domain.Watchlist {
	cloned := w
	if w.Tickers != nil {
		cloned.Tickers = make([]string, len(w.Tickers))
		copy(cloned.Tickers, w.Tickers)
	}
	return cloned
}

// Ensure interface compliance.
var _ ports.WatchlistRepository = (*WatchlistRepository)(nil)

