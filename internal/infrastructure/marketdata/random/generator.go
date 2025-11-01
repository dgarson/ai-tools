package random

import (
	"context"
	"math"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/cursor/stockwatch/internal/domain"
	"github.com/cursor/stockwatch/internal/ports"
)

type streamState struct {
	price         float64
	open          float64
	high          float64
	low           float64
	previousClose float64
	volume        int64
}

// Generator produces pseudo-random market data for a set of ticker symbols.
type Generator struct {
	mu         sync.RWMutex
	basePrices map[string]float64
}

// NewGenerator constructs a new random market data generator.
func NewGenerator(basePrices map[string]float64) *Generator {
	if len(basePrices) == 0 {
		basePrices = defaultBasePrices()
	}

	upper := make(map[string]float64, len(basePrices))
	for symbol, price := range basePrices {
		upper[strings.ToUpper(symbol)] = price
	}

	return &Generator{basePrices: upper}
}

// Subscribe implements the MarketDataStreamer port by emitting random walk updates.
func (g *Generator) Subscribe(ctx context.Context, symbols []string) (<-chan domain.MarketData, error) {
	output := make(chan domain.MarketData)
	symbols = normalizeSymbols(symbols)

	if len(symbols) == 0 {
		close(output)
		return output, nil
	}

	go func() {
		defer close(output)

		states := g.initialStates(symbols)
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		now := time.Now().UTC()
		for _, symbol := range symbols {
			state := states[symbol]
			output <- domain.MarketData{
				Symbol:        symbol,
				Price:         state.price,
				Open:          state.open,
				High:          state.high,
				Low:           state.low,
				PreviousClose: state.previousClose,
				Volume:        state.volume,
				Change:        state.price - state.previousClose,
				ChangePercent: percentChange(state.price, state.previousClose),
				Timestamp:     now,
			}
		}

		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				for _, symbol := range symbols {
					state := states[symbol]
					updateState(rng, state)
					output <- domain.MarketData{
						Symbol:        symbol,
						Price:         state.price,
						Open:          state.open,
						High:          state.high,
						Low:           state.low,
						PreviousClose: state.previousClose,
						Volume:        state.volume,
						Change:        state.price - state.previousClose,
						ChangePercent: percentChange(state.price, state.previousClose),
						Timestamp:     now.UTC(),
					}
				}
			}
		}
	}()

	return output, nil
}

func (g *Generator) initialStates(symbols []string) map[string]*streamState {
	g.mu.RLock()
	defer g.mu.RUnlock()

	states := make(map[string]*streamState, len(symbols))
	for _, symbol := range symbols {
		base := g.basePrices[symbol]
		if base <= 0 {
			base = 100
		}
		previousClose := base * (0.99 + rand.Float64()*0.02)
		states[symbol] = &streamState{
			price:         base,
			open:          base,
			high:          base,
			low:           base,
			previousClose: previousClose,
			volume:        1_000_000 + rand.Int63n(500_000),
		}
	}

	return states
}

func updateState(rng *rand.Rand, state *streamState) {
	if state == nil {
		return
	}

	delta := (rng.Float64()*2 - 1) * 0.015 // +/-1.5%
	newPrice := state.price * (1 + delta)
	if newPrice <= 0 {
		newPrice = state.price
	}

	state.price = math.Round(newPrice*100) / 100
	if state.price > state.high {
		state.high = state.price
	}
	if state.price < state.low {
		state.low = state.price
	}
	state.volume += rng.Int63n(50_000)
}

func percentChange(current, previous float64) float64 {
	if previous == 0 {
		return 0
	}
	return math.Round(((current-previous)/previous)*10000) / 100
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

func defaultBasePrices() map[string]float64 {
	return map[string]float64{
		"AAPL": 175.43,
		"MSFT": 327.82,
		"GOOGL": 141.57,
		"AMZN": 128.12,
		"TSLA": 245.17,
	}
}

// Ensure interface compliance.
var _ ports.MarketDataStreamer = (*Generator)(nil)

