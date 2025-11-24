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

// Position represents an open position in MT5
type Position struct {
	Ticket       int64     `json:"ticket"`
	Symbol       string    `json:"symbol"`
	Type         string    `json:"type"` // BUY or SELL
	Volume       float64   `json:"volume"`
	OpenPrice    float64   `json:"open_price"`
	CurrentPrice float64   `json:"current_price"`
	StopLoss     float64   `json:"stop_loss"`
	TakeProfit   float64   `json:"take_profit"`
	Profit       float64   `json:"profit"`
	Swap         float64   `json:"swap"`
	Commission   float64   `json:"commission"`
	OpenTime     time.Time `json:"open_time"`
}

// AccountInfo represents MT5 account information
type AccountInfo struct {
	Balance        float64   `json:"balance"`
	Equity         float64   `json:"equity"`
	Margin         float64   `json:"margin"`
	FreeMargin     float64   `json:"free_margin"`
	MarginLevel    float64   `json:"margin_level"`
	Profit         float64   `json:"profit"`
	Currency       string    `json:"currency"`
	Leverage       int       `json:"leverage"`
	AccountNumber  string    `json:"account_number"`
	AccountName    string    `json:"account_name"`
	Server         string    `json:"server"`
	Timestamp      time.Time `json:"timestamp"`
}

// Trade represents a completed trade
type Trade struct {
	Ticket       int64     `json:"ticket"`
	OrderID      int64     `json:"order_id"`
	Symbol       string    `json:"symbol"`
	Type         string    `json:"type"`
	Volume       float64   `json:"volume"`
	Price        float64   `json:"price"`
	StopLoss     float64   `json:"stop_loss"`
	TakeProfit   float64   `json:"take_profit"`
	Profit       float64   `json:"profit"`
	Commission   float64   `json:"commission"`
	Swap         float64   `json:"swap"`
	Comment      string    `json:"comment"`
	Magic        int64     `json:"magic"`
	Time         time.Time `json:"time"`
}

// ClosePositionRequest represents a request to close a position
type ClosePositionRequest struct {
	Ticket       int64   `json:"ticket"`
	Volume       float64 `json:"volume,omitempty"` // Partial close if specified
	Slippage     int     `json:"slippage,omitempty"`
}

// ModifyPositionRequest represents a request to modify SL/TP
type ModifyPositionRequest struct {
	Ticket     int64   `json:"ticket"`
	StopLoss   float64 `json:"stop_loss"`
	TakeProfit float64 `json:"take_profit"`
}
