# StockWatch

StockWatch is a Go-based stock market API that provides:

- A watchlist service for tracking custom collections of ticker symbols
- Enriched metadata and aggregated statistics for well-known tickers
- Live market data delivered over WebSocket using a pseudo-real-time generator

The project follows Clean Architecture principles with clearly separated domain, use case, and transport layers. Observability hooks are wired with OpenTelemetry, and the service ships with unit tests for its critical business logic.

## Project Layout

```
cmd/api            // Application entrypoint
internal/domain    // Core domain entities
internal/ports     // Interfaces (ports) describing dependencies
internal/usecase   // Application services (business rules)
internal/infrastructure
  ?? repository    // In-memory adapters for persistence
  ?? marketdata    // Randomized live data generator
internal/transport // HTTP & WebSocket handlers
```

## Getting Started

### Prerequisites

- Go 1.22+

### Installation

```bash
go mod tidy
```

### Running the API

```bash
go run ./cmd/api
```

Environment variables:

- `PORT` (optional): HTTP port to bind, defaults to `8080`.

The server exposes REST endpoints and a WebSocket stream:

| Method | Path                         | Description                                  |
|--------|------------------------------|----------------------------------------------|
| GET    | `/healthz`                   | Health probe                                  |
| GET    | `/tickers`                   | List available tickers                        |
| GET    | `/tickers/{symbol}`          | Retrieve ticker metadata                      |
| GET    | `/tickers/{symbol}/stats`    | Retrieve aggregated stats                     |
| GET    | `/watchlists`                | List all watchlists                           |
| POST   | `/watchlists`                | Create a watchlist                            |
| GET    | `/watchlists/{id}`           | Fetch a watchlist                             |
| DELETE | `/watchlists/{id}`           | Delete a watchlist                            |
| POST   | `/watchlists/{id}/tickers`   | Add a ticker to a watchlist                   |
| DELETE | `/watchlists/{id}/tickers/{symbol}` | Remove a ticker from a watchlist        |

### Live Market Data Stream

Subscribe via WebSocket:

```
ws://localhost:8080/ws/market-data?symbols=AAPL,MSFT
```

The server emits JSON messages shaped as:

```json
{
  "symbol": "AAPL",
  "price": 175.43,
  "open": 175.43,
  "high": 175.53,
  "low": 174.92,
  "previousClose": 174.80,
  "volume": 1029384,
  "change": 0.63,
  "changePercent": 0.36,
  "timestamp": "2025-11-01T12:34:56Z"
}
```

### Testing

```bash
go test ./...
```

Tests cover watchlist business rules and market data streaming behavior. Extend the suite under `internal/usecase` and add integration tests under `test/` as the application evolves.

## Observability

The service initializes an OpenTelemetry tracer provider with a stdout exporter for local development. Replace the exporter in `cmd/api/main.go` with the appropriate collector or vendor integration for production deployments.

