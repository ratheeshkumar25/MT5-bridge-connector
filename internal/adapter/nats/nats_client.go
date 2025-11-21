package nats

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"time"

	natsgo "github.com/nats-io/nats.go"
)

type NatsClient struct {
	url      string
	opts     []natsgo.Option
	conn     *natsgo.Conn
	js       natsgo.JetStreamContext
	enableJS bool
}

// --------------------------------------
// CONFIG
// --------------------------------------

type Config struct {
	URL       string
	CredsFile string
	EnableJet bool
	TLSConfig *tls.Config
}

func New(cfg Config) *NatsClient {
	c := &NatsClient{
		url:      cfg.URL,
		enableJS: cfg.EnableJet,
	}

	c.opts = []natsgo.Option{
		natsgo.Name("mt5-bridge-nats-client"),
		natsgo.ReconnectWait(2 * time.Second),
		natsgo.MaxReconnects(-1),
	}

	if cfg.CredsFile != "" {
		c.opts = append(c.opts, natsgo.UserCredentials(cfg.CredsFile))
	}
	if cfg.TLSConfig != nil {
		c.opts = append(c.opts, natsgo.Secure(cfg.TLSConfig))
	}

	return c
}

// --------------------------------------
// CONNECT
// --------------------------------------

func (c *NatsClient) Connect(ctx context.Context) error {
	nc, err := natsgo.Connect(c.url, c.opts...)
	if err != nil {
		return fmt.Errorf("nats connect: %w", err)
	}
	c.conn = nc

	if c.enableJS {
		js, err := nc.JetStream()
		if err != nil {
			return err
		}
		c.js = js
	}

	return nil
}

// --------------------------------------
// PUBLISH
// --------------------------------------

func (c *NatsClient) Publish(ctx context.Context, subject string, data []byte, useJS bool) error {
	if c.conn == nil {
		return errors.New("nats: not connected")
	}

	if useJS && c.js != nil {
		_, err := c.js.Publish(subject, data)
		return err
	}

	return c.conn.Publish(subject, data)
}

// --------------------------------------
// SUBSCRIBE (FIXED SIGNATURE)
// --------------------------------------

func (c *NatsClient) Subscribe(subject, queue string, handler func(subject string, data []byte)) error {
	if c.conn == nil {
		return errors.New("nats: not connected")
	}

	_, err := c.conn.QueueSubscribe(subject, queue, func(m *natsgo.Msg) {
		handler(m.Subject, m.Data)
	})

	return err
}

// --------------------------------------

func (c *NatsClient) Drain() error {
	if c.conn != nil {
		return c.conn.Drain()
	}
	return nil
}

func (c *NatsClient) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

// --------------------------------------
