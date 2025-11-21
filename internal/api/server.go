package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	nats "github.com/nats-io/nats.go"
)

// Server wraps NATS and exposes REST + WebSocket endpoints.
type Server struct {
	nc *nats.Conn
}

func NewServer(nc *nats.Conn) *Server {
	return &Server{nc: nc}
}

func (s *Server) Run(addr string) error {
	r := mux.NewRouter()

	// REST endpoints
	r.HandleFunc("/v1/quote", s.handleQuote).Methods("POST")
	r.HandleFunc("/v1/order", s.handleOrder).Methods("POST")

	// WebSocket streams
	r.HandleFunc("/ws/prices", s.handleWSPrices)

	srv := &http.Server{Addr: addr, Handler: r}
	log.Printf("API listening on %s\n", addr)
	return srv.ListenAndServe()
}

// Allow WS from any origin for dev
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// -------------------------------
// POST /v1/quote
// -------------------------------
func (s *Server) handleQuote(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Symbol string `json:"symbol"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cmd := map[string]interface{}{
		"MSG":    "QUOTE",
		"SYMBOL": req.Symbol,
	}

	b, _ := json.Marshal(cmd)
	s.nc.Publish("mt5.commands", b)

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

// -------------------------------
// POST /v1/order
// -------------------------------
func (s *Server) handleOrder(w http.ResponseWriter, r *http.Request) {
	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	b, _ := json.Marshal(req)
	s.nc.Publish("mt5.orders", b)

	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"queued"}`))
}

// -------------------------------
// WS /ws/prices
// -------------------------------
func (s *Server) handleWSPrices(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sub, err := s.nc.SubscribeSync("mt5.prices")
	if err != nil {
		conn.Close()
		return
	}
	defer sub.Unsubscribe()

	for {
		msg, err := sub.NextMsgWithContext(context.Background())
		if err != nil {
			conn.Close()
			return
		}

		if err := conn.WriteMessage(websocket.TextMessage, msg.Data); err != nil {
			conn.Close()
			return
		}
	}
}
