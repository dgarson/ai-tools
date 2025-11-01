package ports

import "errors"

var (
	// ErrWatchlistNotFound indicates the requested watchlist cannot be found.
	ErrWatchlistNotFound = errors.New("watchlist not found")
	// ErrTickerAlreadyExists indicates a ticker already exists within a watchlist.
	ErrTickerAlreadyExists = errors.New("ticker already exists in watchlist")
	// ErrTickerNotFound indicates a ticker is absent from the watchlist.
	ErrTickerNotFound = errors.New("ticker not found in watchlist")
)

