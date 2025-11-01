package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"

	"github.com/cursor/stockwatch/internal/infrastructure/marketdata/random"
	"github.com/cursor/stockwatch/internal/infrastructure/repository/memory"
	transporthttp "github.com/cursor/stockwatch/internal/transport/http"
	transportws "github.com/cursor/stockwatch/internal/transport/websocket"
	marketdataUsecase "github.com/cursor/stockwatch/internal/usecase/marketdata"
	tickerUsecase "github.com/cursor/stockwatch/internal/usecase/ticker"
	watchlistUsecase "github.com/cursor/stockwatch/internal/usecase/watchlist"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	logger.Info("starting stockwatch api")

	tp, err := initTracerProvider("stockwatch-api")
	if err != nil {
		logger.Error("failed to initialize tracer provider", slog.Any("error", err))
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(shutdownCtx); err != nil {
			logger.Error("failed to shutdown tracer provider", slog.Any("error", err))
		}
	}()
	otel.SetTextMapPropagator(propagation.TraceContext{})

	watchlistRepo := memory.NewWatchlistRepository()
	seedTickers, seedStats := memory.DefaultTickerSeed()
	tickerRepo := memory.NewTickerRepository(seedTickers, seedStats)
	marketGenerator := random.NewGenerator(nil)

	watchlistSvc := watchlistUsecase.NewService(watchlistRepo, logger)
	tickerSvc := tickerUsecase.NewService(tickerRepo, logger)
	marketSvc := marketdataUsecase.NewService(marketGenerator, logger)

	httpServer := transporthttp.NewServer(watchlistSvc, tickerSvc)
	wsHandler := transportws.NewMarketDataHandler(marketSvc)

	port := getEnv("PORT", "8080")
	srv := &http.Server{
		Addr:    ":" + port,
		Handler: httpServer.Routes(wsHandler),
	}

	go func() {
		logger.Info("http server listening", slog.String("port", port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", slog.Any("error", err))
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.Any("error", err))
	}

	logger.Info("server exited")
}

func initTracerProvider(serviceName string) (*sdktrace.TracerProvider, error) {
	encoder, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, err
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(encoder),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
		)),
	)

	otel.SetTracerProvider(provider)
	return provider, nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

