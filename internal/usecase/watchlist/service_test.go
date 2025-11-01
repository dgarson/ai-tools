package watchlist_test

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cursor/stockwatch/internal/infrastructure/repository/memory"
	"github.com/cursor/stockwatch/internal/ports"
	"github.com/cursor/stockwatch/internal/usecase/watchlist"
)

func TestCreateWatchlist_NormalizesTickers(t *testing.T) {
	repo := memory.NewWatchlistRepository()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := watchlist.NewService(repo, logger)

	ctx := context.Background()

	watchlist, err := svc.CreateWatchlist(ctx, "Tech Giants", "Large cap technology", []string{"aapl", "AAPL", " msft "})
	require.NoError(t, err)
	require.Equal(t, []string{"AAPL", "MSFT"}, watchlist.Tickers)
}

func TestAddTicker_PreventsDuplicates(t *testing.T) {
	repo := memory.NewWatchlistRepository()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := watchlist.NewService(repo, logger)

	ctx := context.Background()

	created, err := svc.CreateWatchlist(ctx, "My Watchlist", "", []string{"AAPL"})
	require.NoError(t, err)

	_, err = svc.AddTicker(ctx, created.ID, "MSFT")
	require.NoError(t, err)

	_, err = svc.AddTicker(ctx, created.ID, "msft")
	require.ErrorIs(t, err, ports.ErrTickerAlreadyExists)
}

func TestRemoveTicker(t *testing.T) {
	repo := memory.NewWatchlistRepository()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := watchlist.NewService(repo, logger)

	ctx := context.Background()

	created, err := svc.CreateWatchlist(ctx, "Growth", "", []string{"AAPL", "MSFT"})
	require.NoError(t, err)

	updated, err := svc.RemoveTicker(ctx, created.ID, "AAPL")
	require.NoError(t, err)
	require.Equal(t, []string{"MSFT"}, updated.Tickers)

	_, err = svc.RemoveTicker(ctx, created.ID, "TSLA")
	require.ErrorIs(t, err, ports.ErrTickerNotFound)
}

