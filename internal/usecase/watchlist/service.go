package watchlist

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/cursor/stockwatch/internal/domain"
	"github.com/cursor/stockwatch/internal/ports"
)

// Service orchestrates watchlist-related use cases.
type Service struct {
	repo   ports.WatchlistRepository
	log    *slog.Logger
	tracer trace.Tracer
}

// NewService constructs a new watchlist service.
func NewService(repo ports.WatchlistRepository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}

	return &Service{
		repo:   repo,
		log:    logger,
		tracer: otel.Tracer("watchlist-service"),
	}
}

// CreateWatchlist creates a new watchlist with the provided attributes.
func (s *Service) CreateWatchlist(ctx context.Context, name, description string, tickers []string) (domain.Watchlist, error) {
	ctx, span := s.tracer.Start(ctx, "Service.CreateWatchlist")
	defer span.End()

	if strings.TrimSpace(name) == "" {
		return domain.Watchlist{}, errors.New("watchlist name is required")
	}

	normalizedTickers := s.normalizeTickers(tickers)
	span.SetAttributes(attribute.Int("ticker.count", len(normalizedTickers)))

	watchlist := domain.Watchlist{
		ID:          uuid.NewString(),
		Name:        strings.TrimSpace(name),
		Description: strings.TrimSpace(description),
		Tickers:     normalizedTickers,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	created, err := s.repo.Create(ctx, watchlist)
	if err != nil {
		span.RecordError(err)
		return domain.Watchlist{}, fmt.Errorf("create watchlist: %w", err)
	}

	return created, nil
}

// GetWatchlist fetches a watchlist by identifier.
func (s *Service) GetWatchlist(ctx context.Context, id string) (domain.Watchlist, error) {
	ctx, span := s.tracer.Start(ctx, "Service.GetWatchlist")
	defer span.End()

	watchlist, err := s.repo.Get(ctx, id)
	if err != nil {
		span.RecordError(err)
		if errors.Is(err, ports.ErrWatchlistNotFound) {
			return domain.Watchlist{}, err
		}
		return domain.Watchlist{}, fmt.Errorf("get watchlist: %w", err)
	}

	return watchlist, nil
}

// ListWatchlists returns all stored watchlists.
func (s *Service) ListWatchlists(ctx context.Context) ([]domain.Watchlist, error) {
	ctx, span := s.tracer.Start(ctx, "Service.ListWatchlists")
	defer span.End()

	watchlists, err := s.repo.List(ctx)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("list watchlists: %w", err)
	}

	span.SetAttributes(attribute.Int("watchlist.count", len(watchlists)))
	return watchlists, nil
}

// DeleteWatchlist removes a watchlist by its identifier.
func (s *Service) DeleteWatchlist(ctx context.Context, id string) error {
	ctx, span := s.tracer.Start(ctx, "Service.DeleteWatchlist")
	defer span.End()

	if err := s.repo.Delete(ctx, id); err != nil {
		span.RecordError(err)
		if errors.Is(err, ports.ErrWatchlistNotFound) {
			return err
		}
		return fmt.Errorf("delete watchlist: %w", err)
	}

	return nil
}

// AddTicker appends a ticker symbol to the watchlist if it is not already present.
func (s *Service) AddTicker(ctx context.Context, id, ticker string) (domain.Watchlist, error) {
	ctx, span := s.tracer.Start(ctx, "Service.AddTicker")
	defer span.End()

	ticker = strings.ToUpper(strings.TrimSpace(ticker))
	if ticker == "" {
		return domain.Watchlist{}, errors.New("ticker symbol is required")
	}

	watchlist, err := s.repo.Get(ctx, id)
	if err != nil {
		span.RecordError(err)
		if errors.Is(err, ports.ErrWatchlistNotFound) {
			return domain.Watchlist{}, err
		}
		return domain.Watchlist{}, fmt.Errorf("load watchlist: %w", err)
	}

	for _, existing := range watchlist.Tickers {
		if existing == ticker {
			return domain.Watchlist{}, ports.ErrTickerAlreadyExists
		}
	}

	watchlist.Tickers = append(watchlist.Tickers, ticker)
	watchlist.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, watchlist); err != nil {
		span.RecordError(err)
		return domain.Watchlist{}, fmt.Errorf("persist watchlist: %w", err)
	}

	return watchlist, nil
}

// RemoveTicker removes a ticker symbol from the watchlist.
func (s *Service) RemoveTicker(ctx context.Context, id, ticker string) (domain.Watchlist, error) {
	ctx, span := s.tracer.Start(ctx, "Service.RemoveTicker")
	defer span.End()

	ticker = strings.ToUpper(strings.TrimSpace(ticker))
	if ticker == "" {
		return domain.Watchlist{}, errors.New("ticker symbol is required")
	}

	watchlist, err := s.repo.Get(ctx, id)
	if err != nil {
		span.RecordError(err)
		if errors.Is(err, ports.ErrWatchlistNotFound) {
			return domain.Watchlist{}, err
		}
		return domain.Watchlist{}, fmt.Errorf("load watchlist: %w", err)
	}

	idx := -1
	for i, existing := range watchlist.Tickers {
		if existing == ticker {
			idx = i
			break
		}
	}

	if idx == -1 {
		return domain.Watchlist{}, ports.ErrTickerNotFound
	}

	watchlist.Tickers = append(watchlist.Tickers[:idx], watchlist.Tickers[idx+1:]...)
	watchlist.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, watchlist); err != nil {
		span.RecordError(err)
		return domain.Watchlist{}, fmt.Errorf("persist watchlist: %w", err)
	}

	return watchlist, nil
}

func (s *Service) normalizeTickers(tickers []string) []string {
	if len(tickers) == 0 {
		return nil
	}

	unique := make(map[string]struct{}, len(tickers))
	result := make([]string, 0, len(tickers))

	for _, t := range tickers {
		symbol := strings.ToUpper(strings.TrimSpace(t))
		if symbol == "" {
			continue
		}

		if _, exists := unique[symbol]; exists {
			continue
		}
		unique[symbol] = struct{}{}
		result = append(result, symbol)
	}

	return result
}

