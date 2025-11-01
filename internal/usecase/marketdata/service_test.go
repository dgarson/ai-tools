package marketdata_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/cursor/stockwatch/internal/infrastructure/marketdata/random"
	"github.com/cursor/stockwatch/internal/usecase/marketdata"
)

func TestServiceStream_EmitsData(t *testing.T) {
	generator := random.NewGenerator(map[string]float64{"AAPL": 150})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := marketdata.NewService(generator, logger)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	dataCh, err := svc.Stream(ctx, []string{"aapl", "AAPL"})
	require.NoError(t, err)

	select {
	case data := <-dataCh:
		require.Equal(t, "AAPL", data.Symbol)
	case <-time.After(500 * time.Millisecond):
		t.Fatal("expected market data within 500ms")
	}
}

func TestServiceStream_NoSymbols(t *testing.T) {
	generator := random.NewGenerator(nil)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := marketdata.NewService(generator, logger)

	_, err := svc.Stream(context.Background(), nil)
	require.ErrorIs(t, err, marketdata.ErrNoSymbols)
}

