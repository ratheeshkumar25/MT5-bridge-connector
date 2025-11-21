package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/domain"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/usecase"
)

type HTTPServer struct {
	srv     *http.Server
	usecase *usecase.OrderUseCase
}

func NewServer(addr string, uc *usecase.OrderUseCase) *HTTPServer {
	mux := http.NewServeMux()

	s := &HTTPServer{
		usecase: uc,
		srv: &http.Server{
			Addr:              addr,
			Handler:           logMiddleware(mux),
			ReadTimeout:       5 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       30 * time.Second,
			ReadHeaderTimeout: 3 * time.Second,
		},
	}

	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/orders", s.handleCreateOrder)

	return s
}

func (s *HTTPServer) Start() error {
	log.Println("HTTP API server starting on", s.srv.Addr)
	return s.srv.ListenAndServe()
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	log.Println("HTTP server shutting down...")
	return s.srv.Shutdown(ctx)
}

func (s *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	resp := map[string]string{"status": "ok"}
	writeJSON(w, http.StatusOK, resp)
}

type createOrderReq struct {
	VertexOrderID string  `json:"vertex_order_id"`
	ClientID      string  `json:"client_id"`
	Symbol        string  `json:"symbol"`
	Side          string  `json:"side"`
	Volume        float64 `json:"volume"`
	Type          string  `json:"type"` // MARKET/LIMIT
}

func (s *HTTPServer) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req createOrderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	if req.VertexOrderID == "" || req.Symbol == "" || req.Side == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing required fields"})
		return
	}

	order := &domain.Order{
		VertexOrderID: req.VertexOrderID,
		ClientID:      req.ClientID,
		Symbol:        req.Symbol,
		Side:          req.Side,
		Volume:        req.Volume,
		Type:          req.Type,
		Status:        "NEW",
	}

	if err := s.usecase.CreateOrder(r.Context(), order); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	resp := map[string]string{
		"vertex_order_id": req.VertexOrderID,
		"status":          "accepted",
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t0 := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(t0))
	})
}
