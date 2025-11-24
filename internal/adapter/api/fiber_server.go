package api

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/domain"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/usecase"
)

// FiberServer implements HTTP API using Fiber framework
type FiberServer struct {
	app     *fiber.App
	usecase *usecase.OrderUseCase
	addr    string
}

// NewFiberServer creates a new Fiber-based HTTP server
func NewFiberServer(addr string, uc *usecase.OrderUseCase) *FiberServer {
	app := fiber.New(fiber.Config{
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
		ErrorHandler: customErrorHandler,
	})

	s := &FiberServer{
		app:     app,
		usecase: uc,
		addr:    addr,
	}

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format:     "[${time}] ${status} - ${latency} ${method} ${path}\n",
		TimeFormat: "15:04:05",
		TimeZone:   "Local",
	}))

	// Routes
	s.setupRoutes()

	return s
}

// setupRoutes configures all API routes
func (s *FiberServer) setupRoutes() {
	// Health check endpoint
	s.app.Get("/health", s.handleHealth)

	// Order endpoints
	s.app.Post("/orders", s.handleCreateOrder)
	s.app.Get("/orders/:id", s.handleGetOrder)
	s.app.Get("/orders", s.handleListOrders)

	// Position endpoints
	s.app.Get("/positions", s.handleGetPositions)
	s.app.Post("/positions/:ticket/close", s.handleClosePosition)
	s.app.Post("/positions/:ticket/modify", s.handleModifyPosition)

	// Account endpoints
	s.app.Get("/account", s.handleGetAccount)
}

// Start begins listening for HTTP requests
func (s *FiberServer) Start() error {
	log.Println("Fiber HTTP API server starting on", s.addr)
	return s.app.Listen(s.addr)
}

// Shutdown gracefully stops the server
func (s *FiberServer) Shutdown(ctx context.Context) error {
	log.Println("Fiber HTTP server shutting down...")
	return s.app.ShutdownWithContext(ctx)
}

// ==================== Handler Functions ====================

// handleHealth returns server status
func (s *FiberServer) handleHealth(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"service":   "mt5-bridge",
	})
}

// CreateOrderRequest defines the structure for creating orders
type CreateOrderRequest struct {
	VertexOrderID string  `json:"vertex_order_id" validate:"required"`
	ClientID      string  `json:"client_id"`
	Symbol        string  `json:"symbol" validate:"required"`
	Side          string  `json:"side" validate:"required,oneof=BUY SELL"`
	Volume        float64 `json:"volume" validate:"required,gt=0"`
	Type          string  `json:"type" validate:"oneof=MARKET LIMIT"`
}

// handleCreateOrder creates a new order
func (s *FiberServer) handleCreateOrder(c *fiber.Ctx) error {
	var req CreateOrderRequest

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid JSON format")
	}

	// Validate required fields
	if req.VertexOrderID == "" || req.Symbol == "" || req.Side == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Missing required fields: vertex_order_id, symbol, side")
	}

	if req.Volume <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Volume must be greater than 0")
	}

	// Validate side
	if req.Side != "BUY" && req.Side != "SELL" {
		return fiber.NewError(fiber.StatusBadRequest, "Side must be BUY or SELL")
	}

	// Create domain order
	order := &domain.Order{
		VertexOrderID: req.VertexOrderID,
		ClientID:      req.ClientID,
		Symbol:        req.Symbol,
		Side:          req.Side,
		Volume:        req.Volume,
		Type:          req.Type,
		Status:        "NEW",
	}

	// Execute order through usecase
	if err := s.usecase.CreateOrder(c.Context(), order); err != nil {
		log.Printf("Error creating order: %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, fmt.Sprintf("Failed to create order: %v", err))
	}
	fmt.Println("Order created successfully:", req.VertexOrderID)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"vertex_order_id": req.VertexOrderID,
		"status":          "accepted",
		"message":         "Order submitted successfully",
		"timestamp":       time.Now().UTC().Format(time.RFC3339),
	})
}

// handleGetOrder retrieves a specific order by ID
func (s *FiberServer) handleGetOrder(c *fiber.Ctx) error {
	orderID := c.Params("id")

	if orderID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Order ID is required")
	}

	// TODO: Implement GetOrder in usecase
	// For now, return a placeholder response
	return c.JSON(fiber.Map{
		"order_id": orderID,
		"status":   "pending",
		"message":  "Order retrieval not yet implemented",
	})
}

// handleListOrders retrieves all orders
func (s *FiberServer) handleListOrders(c *fiber.Ctx) error {
	// Optional query parameters
	clientID := c.Query("client_id")
	status := c.Query("status")
	limit := c.QueryInt("limit", 100)
	offset := c.QueryInt("offset", 0)

	// TODO: Implement ListOrders in usecase
	// For now, return a placeholder response
	return c.JSON(fiber.Map{
		"orders": []interface{}{},
		"meta": fiber.Map{
			"client_id": clientID,
			"status":    status,
			"limit":     limit,
			"offset":    offset,
			"total":     0,
		},
		"message": "Order listing not yet implemented",
	})
}

// handleGetPositions retrieves all open positions
func (s *FiberServer) handleGetPositions(c *fiber.Ctx) error {
	symbol := c.Query("symbol", "")

	// TODO: Need to add GetPositions to usecase
	// For now, return placeholder
	// In production, this should go through the usecase layer

	return c.JSON(fiber.Map{
		"positions": []interface{}{},
		"symbol":    symbol,
		"message":   "Position retrieval - integrate with usecase",
	})
}

// handleClosePosition closes an open position
func (s *FiberServer) handleClosePosition(c *fiber.Ctx) error {
	ticket := c.Params("ticket")
	if ticket == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Ticket is required")
	}

	var req struct {
		Volume   float64 `json:"volume,omitempty"`
		Slippage int     `json:"slippage,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		// Body is optional for close position
		req.Volume = 0
		req.Slippage = 20
	}

	return c.JSON(fiber.Map{
		"ticket":  ticket,
		"status":  "pending",
		"message": "Position close - integrate with usecase",
	})
}

// handleModifyPosition modifies SL/TP of a position
func (s *FiberServer) handleModifyPosition(c *fiber.Ctx) error {
	ticket := c.Params("ticket")
	if ticket == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Ticket is required")
	}

	var req struct {
		StopLoss   float64 `json:"stop_loss"`
		TakeProfit float64 `json:"take_profit"`
	}

	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid JSON format")
	}

	return c.JSON(fiber.Map{
		"ticket":      ticket,
		"stop_loss":   req.StopLoss,
		"take_profit": req.TakeProfit,
		"status":      "pending",
		"message":     "Position modify - integrate with usecase",
	})
}

// handleGetAccount retrieves account information
func (s *FiberServer) handleGetAccount(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.Context(), 10*time.Second)
	defer cancel()

	// TODO: Add GetAccountInfo to usecase
	_ = ctx

	return c.JSON(fiber.Map{
		"balance":      0.0,
		"equity":       0.0,
		"margin":       0.0,
		"free_margin":  0.0,
		"margin_level": 0.0,
		"profit":       0.0,
		"currency":     "USD",
		"message":      "Account info - integrate with usecase",
	})
}

// ==================== Custom Error Handler ====================

// customErrorHandler handles all errors in a consistent format
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	// Check if it's a Fiber error
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error":     message,
		"status":    code,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
