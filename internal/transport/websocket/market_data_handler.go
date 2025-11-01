package websocket

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	marketdataUsecase "github.com/cursor/stockwatch/internal/usecase/marketdata"
)

// MarketDataHandler serves live market data via WebSocket.
type MarketDataHandler struct {
	marketSvc *marketdataUsecase.Service
	upgrader  websocket.Upgrader
}

// NewMarketDataHandler constructs a WebSocket handler for market data updates.
func NewMarketDataHandler(marketSvc *marketdataUsecase.Service) *MarketDataHandler {
	return &MarketDataHandler{
		marketSvc: marketSvc,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// ServeHTTP upgrades the connection and streams market data frames.
func (h *MarketDataHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	symbols := parseSymbols(r.URL.Query().Get("symbols"))
	if len(symbols) == 0 {
		http.Error(w, "query parameter 'symbols' is required", http.StatusBadRequest)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "failed to upgrade connection", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	dataCh, err := h.marketSvc.Stream(ctx, symbols)
	if err != nil {
		_ = conn.WriteJSON(map[string]string{"error": err.Error()})
		return
	}

	go h.listenForClose(conn, cancel)

	for {
		select {
		case <-ctx.Done():
			return
		case data, ok := <-dataCh:
			if !ok {
				return
			}

			payload, marshalErr := json.Marshal(data)
			if marshalErr != nil {
				_ = conn.WriteJSON(map[string]string{"error": marshalErr.Error()})
				continue
			}

			conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		}
	}
}

func (h *MarketDataHandler) listenForClose(conn *websocket.Conn, cancel context.CancelFunc) {
	defer cancel()
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
	}
}

func parseSymbols(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		s := strings.ToUpper(strings.TrimSpace(part))
		if s == "" {
			continue
		}
		result = append(result, s)
	}
	return result
}

