package inbound

import "context"

// IngressHandler handles incoming raw payloads from the API/Ingress layer.
// Keep it minimal and return error for upstream to map to HTTP codes.
type IngressHandler interface {
	HandleNewOrder(ctx context.Context, payload []byte) error
}
