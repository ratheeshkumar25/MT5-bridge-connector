package mtsocket

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/domain"
)

// TCPClient implements a robust session to the MTsocket EA.
type TCPClient struct {
	addr           string
	connMu         sync.RWMutex
	conn           net.Conn
	readCancel     context.CancelFunc
	writerCh       chan []byte
	respWaiters    sync.Map // map[reqID]chan domain.MTResponse
	outstanding    sync.Map
	closedFlag     int32
	heartbeatFreq  time.Duration
	dialTimeout    time.Duration
	reconnectDelay time.Duration
	maxBackoff     time.Duration
	seq            uint64
	onMessage      func(domain.MTResponse)
	logger         func(string)
}

// ==========================
// Constructor + Options
// ==========================

type Option func(*TCPClient)

func New(addr string, opts ...Option) *TCPClient {
	c := &TCPClient{
		addr:           addr,
		writerCh:       make(chan []byte, 1024),
		heartbeatFreq:  10 * time.Second,
		dialTimeout:    5 * time.Second,
		reconnectDelay: 1 * time.Second,
		maxBackoff:     30 * time.Second,
		logger:         func(s string) { fmt.Println("[mtsocket]", s) },
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

func WithOnMessage(fn func(domain.MTResponse)) Option {
	return func(c *TCPClient) { c.onMessage = fn }
}

func (c *TCPClient) OnMessage(fn func(domain.MTResponse)) {
	c.onMessage = fn
}

// ==========================
// Connect
// ==========================

func (c *TCPClient) Connect(ctx context.Context) error {
	var dialErr error
	connected := make(chan struct{})

	go func() {
		backoff := c.reconnectDelay

		for {
			if atomic.LoadInt32(&c.closedFlag) == 1 {
				return
			}

			c.logger(fmt.Sprintf("dialing %s", c.addr))
			conn, err := net.DialTimeout("tcp", c.addr, c.dialTimeout)
			if err != nil {
				c.logger(fmt.Sprintf("dial error: %v, backoff %s", err, backoff))
				time.Sleep(backoff + time.Duration(rand.Intn(500))*time.Millisecond)

				backoff *= 2
				if backoff > c.maxBackoff {
					backoff = c.maxBackoff
				}

				dialErr = err
				continue
			}

			// Connected
			c.connMu.Lock()
			c.conn = conn
			c.connMu.Unlock()

			// Reset backoff and notify
			backoff = c.reconnectDelay
			select {
			case connected <- struct{}{}:
			default:
			}

			// Start read/write loops
			readCtx, cancel := context.WithCancel(context.Background())
			c.readCancel = cancel

			go c.readLoop(readCtx, conn)
			go c.writerLoop(conn)
			go c.heartbeatLoop(readCtx)

			<-readCtx.Done()

			// Cleanup
			c.connMu.Lock()
			if c.conn != nil {
				c.conn.Close()
				c.conn = nil
			}
			c.connMu.Unlock()

			if atomic.LoadInt32(&c.closedFlag) == 1 {
				return
			}

			// Resend messages
			c.resendOutstanding()
		}
	}()

	select {
	case <-connected:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(10 * time.Second):
		if dialErr != nil {
			return dialErr
		}
		return errors.New("timeout connecting to mtsocket")
	}
}

// ==========================
// Close
// ==========================

func (c *TCPClient) Close() error {
	if !atomic.CompareAndSwapInt32(&c.closedFlag, 0, 1) {
		return nil
	}

	if c.readCancel != nil {
		c.readCancel()
	}

	c.connMu.Lock()
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
	c.connMu.Unlock()

	close(c.writerCh)
	return nil
}

// ==========================
// SendOrder
// ==========================

func (c *TCPClient) SendOrder(ctx context.Context, o *domain.Order) (string, error) {
	reqID := c.nextReqID()

	payload := map[string]interface{}{
		"req_id": reqID,
		"type":   "order",
		"body":   o,
		"ts":     time.Now().UTC().Format(time.RFC3339Nano),
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	waitCh := make(chan domain.MTResponse, 1)
	c.respWaiters.Store(reqID, waitCh)
	c.outstanding.Store(reqID, b)

	select {
	case c.writerCh <- frame(b):
		return reqID, nil
	case <-ctx.Done():
		c.respWaiters.Delete(reqID)
		c.outstanding.Delete(reqID)
		return "", ctx.Err()
	case <-time.After(3 * time.Second):
		c.respWaiters.Delete(reqID)
		c.outstanding.Delete(reqID)
		return "", errors.New("send queue full")
	}
}

// ==========================
// ClosePosition
// ==========================

func (c *TCPClient) ClosePosition(ctx context.Context, req *domain.ClosePositionRequest) (string, error) {
	reqID := c.nextReqID()

	payload := map[string]interface{}{
		"req_id": reqID,
		"type":   "close_position",
		"body":   req,
		"ts":     time.Now().UTC().Format(time.RFC3339Nano),
	}

	return c.sendRequest(ctx, reqID, payload)
}

// ==========================
// ModifyPosition
// ==========================

func (c *TCPClient) ModifyPosition(ctx context.Context, req *domain.ModifyPositionRequest) (string, error) {
	reqID := c.nextReqID()

	payload := map[string]interface{}{
		"req_id": reqID,
		"type":   "modify_position",
		"body":   req,
		"ts":     time.Now().UTC().Format(time.RFC3339Nano),
	}

	return c.sendRequest(ctx, reqID, payload)
}

// ==========================
// GetPositions
// ==========================

func (c *TCPClient) GetPositions(ctx context.Context, symbol string) (string, error) {
	reqID := c.nextReqID()

	body := map[string]interface{}{}
	if symbol != "" {
		body["symbol"] = symbol
	}

	payload := map[string]interface{}{
		"req_id": reqID,
		"type":   "get_positions",
		"body":   body,
		"ts":     time.Now().UTC().Format(time.RFC3339Nano),
	}

	return c.sendRequest(ctx, reqID, payload)
}

// ==========================
// GetAccountInfo
// ==========================

func (c *TCPClient) GetAccountInfo(ctx context.Context) (string, error) {
	reqID := c.nextReqID()

	payload := map[string]interface{}{
		"req_id": reqID,
		"type":   "get_account",
		"ts":     time.Now().UTC().Format(time.RFC3339Nano),
	}

	return c.sendRequest(ctx, reqID, payload)
}

// ==========================
// sendRequest (helper)
// ==========================

func (c *TCPClient) sendRequest(ctx context.Context, reqID string, payload map[string]interface{}) (string, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	waitCh := make(chan domain.MTResponse, 1)
	c.respWaiters.Store(reqID, waitCh)
	c.outstanding.Store(reqID, b)

	select {
	case c.writerCh <- frame(b):
		return reqID, nil
	case <-ctx.Done():
		c.respWaiters.Delete(reqID)
		c.outstanding.Delete(reqID)
		return "", ctx.Err()
	case <-time.After(3 * time.Second):
		c.respWaiters.Delete(reqID)
		c.outstanding.Delete(reqID)
		return "", errors.New("send queue full")
	}
}

// ==========================
// WaitForResponse
// ==========================

func (c *TCPClient) WaitForResponse(ctx context.Context, reqID string) (domain.MTResponse, error) {
	val, ok := c.respWaiters.Load(reqID)
	if !ok {
		return domain.MTResponse{}, errors.New("no waiter for reqID")
	}

	ch := val.(chan domain.MTResponse)

	select {
	case r := <-ch:
		return r, nil
	case <-ctx.Done():
		return domain.MTResponse{}, ctx.Err()
	}
}

// ==========================
// Helpers (read/write loops)
// ==========================

func frame(payload []byte) []byte {
	l := uint32(len(payload))
	buf := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(buf[:4], l)
	copy(buf[4:], payload)
	return buf
}

func (c *TCPClient) readLoop(ctx context.Context, conn net.Conn) {
	reader := bufio.NewReader(conn)

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		header := make([]byte, 4)
		_, err := io.ReadFull(reader, header)
		if err != nil {
			if c.readCancel != nil {
				c.readCancel()
			}
			return
		}

		length := binary.BigEndian.Uint32(header)
		if length == 0 || length > 10<<20 {
			if c.readCancel != nil {
				c.readCancel()
			}
			return
		}

		data := make([]byte, length)
		_, err = io.ReadFull(reader, data)
		if err != nil {
			if c.readCancel != nil {
				c.readCancel()
			}
			return
		}

		var resp domain.MTResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			continue
		}

		// CORRELATED RESPONSE
		if val, ok := c.respWaiters.Load(resp.ReqID); ok {
			ch := val.(chan domain.MTResponse)
			select {
			case ch <- resp:
			default:
			}
			c.respWaiters.Delete(resp.ReqID)
			c.outstanding.Delete(resp.ReqID)
			continue
		}

		// UNSOLICITED (fills, events)
		if c.onMessage != nil {
			go c.onMessage(resp)
		}
	}
}

func (c *TCPClient) writerLoop(conn net.Conn) {
	for b := range c.writerCh {
		if conn == nil {
			continue
		}
		conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		_, err := conn.Write(b)
		if err != nil {
			if c.readCancel != nil {
				c.readCancel()
			}
			return
		}
	}
}

func (c *TCPClient) heartbeatLoop(ctx context.Context) {
	tick := time.NewTicker(c.heartbeatFreq)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			ping := map[string]interface{}{
				"req_id": c.nextReqID(),
				"type":   "ping",
				"ts":     time.Now().UTC().Format(time.RFC3339Nano),
			}

			b, _ := json.Marshal(ping)

			select {
			case c.writerCh <- frame(b):
			default:
				if c.readCancel != nil {
					c.readCancel()
				}
				return
			}
		}
	}
}

func (c *TCPClient) resendOutstanding() {
	c.outstanding.Range(func(_, v interface{}) bool {
		if b, ok := v.([]byte); ok {
			select {
			case c.writerCh <- frame(b):
			default:
			}
		}
		return true
	})
}

func (c *TCPClient) nextReqID() string {
	n := atomic.AddUint64(&c.seq, 1)
	return fmt.Sprintf("r-%d-%d", time.Now().Unix(), n)
}
