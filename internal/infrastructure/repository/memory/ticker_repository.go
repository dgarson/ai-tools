package memory

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/cursor/stockwatch/internal/domain"
	"github.com/cursor/stockwatch/internal/ports"
)

// TickerRepository provides an in-memory implementation for ticker metadata and stats.
type TickerRepository struct {
	mu      sync.RWMutex
	tickers map[string]domain.Ticker
	stats   map[string]domain.MarketStats
}

// NewTickerRepository constructs a TickerRepository populated with the provided seed data.
func NewTickerRepository(seedTickers []domain.Ticker, seedStats []domain.MarketStats) *TickerRepository {
	repo := &TickerRepository{
		tickers: make(map[string]domain.Ticker, len(seedTickers)),
		stats:   make(map[string]domain.MarketStats, len(seedStats)),
	}

	for _, ticker := range seedTickers {
		repo.tickers[strings.ToUpper(ticker.Symbol)] = ticker
	}

	for _, stat := range seedStats {
		repo.stats[strings.ToUpper(stat.Symbol)] = stat
	}

	return repo
}

// List returns all tickers stored within the repository.
func (r *TickerRepository) List(_ context.Context) ([]domain.Ticker, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.tickers) == 0 {
		return []domain.Ticker{}, nil
	}

	result := make([]domain.Ticker, 0, len(r.tickers))
	for _, ticker := range r.tickers {
		result = append(result, ticker)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Symbol < result[j].Symbol
	})

	return result, nil
}

// Get returns a ticker by symbol, case insensitive.
func (r *TickerRepository) Get(_ context.Context, symbol string) (domain.Ticker, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ticker, ok := r.tickers[strings.ToUpper(symbol)]
	if !ok {
		return domain.Ticker{}, fmt.Errorf("ticker %s not found", symbol)
	}

	return ticker, nil
}

// GetStats retrieves metrics for a ticker symbol.
func (r *TickerRepository) GetStats(_ context.Context, symbol string) (domain.MarketStats, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stats, ok := r.stats[strings.ToUpper(symbol)]
	if !ok {
		return domain.MarketStats{}, fmt.Errorf("stats for %s not found", symbol)
	}

	return stats, nil
}

// Ensure interface compliance.
var _ ports.TickerRepository = (*TickerRepository)(nil)

