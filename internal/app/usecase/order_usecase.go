package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/domain"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/port/outbound"
)

type OrderUseCase struct {
	repo        outbound.OrderRepository
	nats        outbound.NatsPublisher
	mt5         outbound.MT5Client
	sendTimeout time.Duration
}

func NewOrderUseCase(repo outbound.OrderRepository, nats outbound.NatsPublisher, mt5 outbound.MT5Client) *OrderUseCase {
	return &OrderUseCase{
		repo:        repo,
		nats:        nats,
		mt5:         mt5,
		sendTimeout: 10 * time.Second,
	}
}

// CreateOrder orchestration:
// 1) Idempotent persist
// 2) Publish incoming event (best-effort)
// 3) Send to MT5 (blocking send + wait for ack within timeout)
// 4) Update DB + publish status
func (u *OrderUseCase) CreateOrder(ctx context.Context, o *domain.Order) error {
	// 1) persist (idempotent logic should be in repo)
	if err := u.repo.Save(ctx, o); err != nil {
		return fmt.Errorf("repo save: %w", err)
	}

	// 2) publish incoming
	evt := domain.OrderEvent{
		VertexOrderID: o.VertexOrderID,
		Status:        "received",
		Timestamp:     time.Now(),
	}
	if b, err := json.Marshal(evt); err == nil {
		_ = u.nats.Publish(context.Background(), "orders.incoming", b, false)
	}

	// 3) send to MT5
	sendCtx, cancel := context.WithTimeout(ctx, u.sendTimeout)
	defer cancel()
	reqID, err := u.mt5.SendOrder(sendCtx, o)
	if err != nil {
		// update DB and publish failure
		o.Status = "SEND_FAILED"
		_ = u.repo.Update(context.Background(), o)

		evt := domain.OrderEvent{
			VertexOrderID: o.VertexOrderID,
			Status:        o.Status,
			Error:         err.Error(),
			Timestamp:     time.Now(),
		}
		if b, merr := json.Marshal(evt); merr == nil {
			_ = u.nats.Publish(context.Background(), "orders.status", b, false)
		}
		return fmt.Errorf("mt5 send: %w", err)
	}

	// wait for response
	waitCtx, waitCancel := context.WithTimeout(ctx, u.sendTimeout)
	defer waitCancel()
	resp, werr := u.mt5.WaitForResponse(waitCtx, reqID)
	if werr != nil {
		o.Status = "ACK_TIMEOUT"
		_ = u.repo.Update(context.Background(), o)

		evt := domain.OrderEvent{
			VertexOrderID: o.VertexOrderID,
			Status:        o.Status,
			Error:         werr.Error(),
			Timestamp:     time.Now(),
		}
		if b, merr := json.Marshal(evt); merr == nil {
			_ = u.nats.Publish(context.Background(), "orders.status", b, false)
		}
		return fmt.Errorf("wait response: %w", werr)
	}

	// interpret response status
	if resp.Status == "ok" || resp.Status == "ack" || resp.Status == "sent" {
		o.Status = "SENT"
	} else {
		o.Status = "REJECTED"
	}

	// persist update
	if err := u.repo.Update(context.Background(), o); err != nil {
		return fmt.Errorf("repo update: %w", err)
	}

	// publish status event with raw response
	evt2 := struct {
		Event domain.OrderEvent `json:"event"`
		Raw   domain.MTResponse `json:"raw"`
	}{
		Event: domain.OrderEvent{
			VertexOrderID: o.VertexOrderID,
			Status:        o.Status,
			Timestamp:     time.Now(),
		},
		Raw: resp,
	}

	if b, err := json.Marshal(evt2); err == nil {
		_ = u.nats.Publish(context.Background(), "orders.status", b, false)
	}

	return nil
}
