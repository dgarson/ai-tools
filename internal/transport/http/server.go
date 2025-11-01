package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/cursor/stockwatch/internal/ports"
	tickerUsecase "github.com/cursor/stockwatch/internal/usecase/ticker"
	watchlistUsecase "github.com/cursor/stockwatch/internal/usecase/watchlist"
)

// Server exposes HTTP handlers for the stock watch application.
type Server struct {
	watchlistSvc *watchlistUsecase.Service
	tickerSvc    *tickerUsecase.Service
}

// NewServer constructs an HTTP server with the required dependencies.
func NewServer(watchlistSvc *watchlistUsecase.Service, tickerSvc *tickerUsecase.Service) *Server {
	return &Server{
		watchlistSvc: watchlistSvc,
		tickerSvc:    tickerSvc,
	}
}

// Routes wires the HTTP endpoints.
func (s *Server) Routes(marketDataHandler http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/tickers", func(r chi.Router) {
		r.Get("/", s.handleListTickers)
		r.Get("/{symbol}", s.handleGetTicker)
		r.Get("/{symbol}/stats", s.handleGetTickerStats)
	})

	r.Route("/watchlists", func(r chi.Router) {
		r.Get("/", s.handleListWatchlists)
		r.Post("/", s.handleCreateWatchlist)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", s.handleGetWatchlist)
			r.Delete("/", s.handleDeleteWatchlist)
			r.Route("/tickers", func(r chi.Router) {
				r.Get("/", s.handleListWatchlistTickers)
				r.Post("/", s.handleAddTicker)
				r.Delete("/{symbol}", s.handleRemoveTicker)
			})
		})
	})

	if marketDataHandler != nil {
		r.Handle("/ws/market-data", marketDataHandler)
	}

	return otelhttp.NewHandler(r, "http-server")
}

type createWatchlistRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tickers     []string `json:"tickers"`
}

type addTickerRequest struct {
	Symbol string `json:"symbol"`
}

type watchlistTickersResponse struct {
	ID      string   `json:"id"`
	Tickers []string `json:"tickers"`
}

func (s *Server) handleCreateWatchlist(w http.ResponseWriter, r *http.Request) {
	var req createWatchlistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	watchlist, err := s.watchlistSvc.CreateWatchlist(r.Context(), req.Name, req.Description, req.Tickers)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, watchlist)
}

func (s *Server) handleListWatchlists(w http.ResponseWriter, r *http.Request) {
	watchlists, err := s.watchlistSvc.ListWatchlists(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, watchlists)
}

func (s *Server) handleGetWatchlist(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	watchlist, err := s.watchlistSvc.GetWatchlist(r.Context(), id)
	if err != nil {
		s.handleWatchlistError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, watchlist)
}

func (s *Server) handleDeleteWatchlist(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.watchlistSvc.DeleteWatchlist(r.Context(), id); err != nil {
		s.handleWatchlistError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListWatchlistTickers(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	watchlist, err := s.watchlistSvc.GetWatchlist(r.Context(), id)
	if err != nil {
		s.handleWatchlistError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, watchlistTickersResponse{ID: watchlist.ID, Tickers: watchlist.Tickers})
}

func (s *Server) handleAddTicker(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req addTickerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	watchlist, err := s.watchlistSvc.AddTicker(r.Context(), id, req.Symbol)
	if err != nil {
		s.handleWatchlistError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, watchlist)
}

func (s *Server) handleRemoveTicker(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	symbol := chi.URLParam(r, "symbol")
	watchlist, err := s.watchlistSvc.RemoveTicker(r.Context(), id, symbol)
	if err != nil {
		s.handleWatchlistError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, watchlist)
}

func (s *Server) handleListTickers(w http.ResponseWriter, r *http.Request) {
	tickers, err := s.tickerSvc.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, tickers)
}

func (s *Server) handleGetTicker(w http.ResponseWriter, r *http.Request) {
	symbol := chi.URLParam(r, "symbol")
	ticker, err := s.tickerSvc.Get(r.Context(), symbol)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, ticker)
}

func (s *Server) handleGetTickerStats(w http.ResponseWriter, r *http.Request) {
	symbol := chi.URLParam(r, "symbol")
	stats, err := s.tickerSvc.Stats(r.Context(), symbol)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handleWatchlistError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ports.ErrWatchlistNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ports.ErrTickerAlreadyExists):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, ports.ErrTickerNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		if strings.Contains(strings.ToLower(err.Error()), "required") {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

