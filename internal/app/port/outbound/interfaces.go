package outbound

import (
	"context"

	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/domain"
)

// OrderRepository manages persistence of orders.
type OrderRepository interface {
	Save(ctx context.Context, order *domain.Order) error
	Update(ctx context.Context, order *domain.Order) error
	Get(ctx context.Context, vertexOrderID string) (*domain.Order, error)
	Close() error
}

// NatsPublisher is adapter-agnostic publisher/subscriber contract.
// Adapters that wrap NATS should convert nats.Msg -> []byte and call handler.
type NatsPublisher interface {
	Connect(ctx context.Context) error
	Publish(ctx context.Context, subject string, data []byte, useJS bool) error
	// Subscribe sets a handler for raw payloads (subject and bytes). If queueGroup non-empty,
	// subscriber should use a queue group.
	Subscribe(subject, queueGroup string, handler func(subject string, data []byte)) error
	Drain() error
	Close()
}

// MT5Client abstracts the MTsocket/TCP adapter.
type MT5Client interface {
	Connect(ctx context.Context) error
	// SendOrder returns a reqID that can be awaited with WaitForResponse
	SendOrder(ctx context.Context, o *domain.Order) (string, error)
	// WaitForResponse blocks until MTResponse for reqID or ctx canceled.
	WaitForResponse(ctx context.Context, reqID string) (domain.MTResponse, error)
	// OnMessage registers a callback for unsolicited messages (fills/updates).
	OnMessage(fn func(domain.MTResponse))
	Close() error
}
