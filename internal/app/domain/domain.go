package domain

import (
	"encoding/json"
	"time"
)

type Order struct {
	VertexOrderID string    `json:"vertex_order_id"`
	ClientID      string    `json:"client_id"`
	Symbol        string    `json:"symbol"`
	Side          string    `json:"side"`
	Volume        float64   `json:"volume"`
	Type          string    `json:"type"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at,omitempty"`
	UpdatedAt     time.Time `json:"updated_at,omitempty"`
}

type OrderEvent struct {
	VertexOrderID string    `json:"vertex_order_id"`
	Status        string    `json:"status"`
	MT5OrderID    string    `json:"mt5_order_id,omitempty"`
	Error         string    `json:"error,omitempty"`
	Timestamp     time.Time `json:"timestamp,omitempty"`
}

// MTResponse models the framed JSON response returned by MTsocket EA.
// Adapters should unmarshal the EA payload into this type before handing
// it to usecases.
type MTResponse struct {
	ReqID     string          `json:"req_id"`
	Type      string          `json:"type"`
	Status    string          `json:"status"`
	Body      json.RawMessage `json:"body,omitempty"`
	MT5Order  string          `json:"mt5_order_id,omitempty"`
	Timestamp string          `json:"ts,omitempty"`
}
