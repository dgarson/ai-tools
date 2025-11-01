package ticker

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/cursor/stockwatch/internal/domain"
	"github.com/cursor/stockwatch/internal/ports"
)

// Service provides read-only access to ticker information and metrics.
type Service struct {
	repo   ports.TickerRepository
	log    *slog.Logger
	tracer trace.Tracer
}

// NewService constructs a ticker service.
func NewService(repo ports.TickerRepository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}

	return &Service{
		repo:   repo,
		log:    logger,
		tracer: otel.Tracer("ticker-service"),
	}
}

// List returns all known tickers.
func (s *Service) List(ctx context.Context) ([]domain.Ticker, error) {
	ctx, span := s.tracer.Start(ctx, "Service.List")
	defer span.End()

	tickers, err := s.repo.List(ctx)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("list tickers: %w", err)
	}

	span.SetAttributes(attribute.Int("ticker.count", len(tickers)))
	return tickers, nil
}

// Get retrieves a ticker by symbol.
func (s *Service) Get(ctx context.Context, symbol string) (domain.Ticker, error) {
	ctx, span := s.tracer.Start(ctx, "Service.Get")
	defer span.End()

	ticker, err := s.repo.Get(ctx, symbol)
	if err != nil {
		span.RecordError(err)
		return domain.Ticker{}, fmt.Errorf("get ticker %s: %w", symbol, err)
	}

	span.SetAttributes(attribute.String("ticker.symbol", ticker.Symbol))
	return ticker, nil
}

// Stats fetches aggregated statistics for a ticker symbol.
func (s *Service) Stats(ctx context.Context, symbol string) (domain.MarketStats, error) {
	ctx, span := s.tracer.Start(ctx, "Service.Stats")
	defer span.End()

	stats, err := s.repo.GetStats(ctx, symbol)
	if err != nil {
		span.RecordError(err)
		return domain.MarketStats{}, fmt.Errorf("get stats %s: %w", symbol, err)
	}

	span.SetAttributes(attribute.String("ticker.symbol", stats.Symbol))
	return stats, nil
}

