package worker

import (
	"encoding/json"
	"fmt"
	"log"

	nats "github.com/nats-io/nats.go"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/connector"
)

// Worker listens to NATS subjects and forwards commands to the MT5 connector.
type Worker struct {
	nc   *nats.Conn
	c    *connector.TCPClient
	subs []*nats.Subscription
}

func NewWorker(nc *nats.Conn, c *connector.TCPClient) *Worker {
	return &Worker{nc: nc, c: c}
}

func (w *Worker) Start() error {
	// ----------------------------
	// SUBSCRIBE: Order messages
	// ----------------------------
	so, err := w.nc.Subscribe("mt5.orders", func(m *nats.Msg) {
		var cmd map[string]interface{}
		if err := json.Unmarshal(m.Data, &cmd); err != nil {
			log.Printf("bad order payload: %v", err)
			return
		}

		if err := w.c.Send(cmd); err != nil {
			log.Printf("send to connector err: %v", err)
			return
		}

		fmt.Println("order forwarded to MT5 connector")
	})
	if err != nil {
		return err
	}
	w.subs = append(w.subs, so)

	// ----------------------------
	// SUBSCRIBE: Generic MT5 commands (QUOTE, TRACK_PRICES, etc.)
	// ----------------------------
	sc, err := w.nc.Subscribe("mt5.commands", func(m *nats.Msg) {
		var cmd map[string]interface{}
		if err := json.Unmarshal(m.Data, &cmd); err != nil {
			log.Printf("bad cmd payload: %v", err)
			return
		}

		if err := w.c.Send(cmd); err != nil {
			log.Printf("send to connector err: %v", err)
			return
		}
	})
	if err != nil {
		return err
	}
	w.subs = append(w.subs, sc)

	return nil
}

func (w *Worker) Stop() {
	for _, s := range w.subs {
		s.Unsubscribe()
	}
}
