package marketdata

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/cursor/stockwatch/internal/domain"
	"github.com/cursor/stockwatch/internal/ports"
)

// ErrNoSymbols indicates that no ticker symbols were provided for subscription.
var ErrNoSymbols = errors.New("no ticker symbols specified")

// Service provides access to live market data streams.
type Service struct {
	streamer ports.MarketDataStreamer
	log      *slog.Logger
	tracer   trace.Tracer
}

// NewService creates a market data service.
func NewService(streamer ports.MarketDataStreamer, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}

	return &Service{
		streamer: streamer,
		log:      logger,
		tracer:   otel.Tracer("marketdata-service"),
	}
}

// Stream subscribes to a live data feed for the provided symbols.
func (s *Service) Stream(ctx context.Context, symbols []string) (<-chan domain.MarketData, error) {
	ctx, span := s.tracer.Start(ctx, "Service.Stream")
	defer span.End()

	normalized := normalizeSymbols(symbols)
	if len(normalized) == 0 {
		span.RecordError(ErrNoSymbols)
		return nil, ErrNoSymbols
	}

	span.SetAttributes(attribute.String("symbols", strings.Join(normalized, ",")))

	dataCh, err := s.streamer.Subscribe(ctx, normalized)
	if err != nil {
		span.RecordError(err)
		return nil, fmt.Errorf("subscribe market data: %w", err)
	}

	return dataCh, nil
}

func normalizeSymbols(symbols []string) []string {
	unique := make(map[string]struct{}, len(symbols))
	result := make([]string, 0, len(symbols))

	for _, symbol := range symbols {
		s := strings.ToUpper(strings.TrimSpace(symbol))
		if s == "" {
			continue
		}

		if _, exists := unique[s]; exists {
			continue
		}

		unique[s] = struct{}{}
		result = append(result, s)
	}

	return result
}

