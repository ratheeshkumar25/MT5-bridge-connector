package connector

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// Message is a dynamic JSON message from MT5
type Message map[string]interface{}

func (m Message) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

type TCPClient struct {
	addr      string
	conn      net.Conn
	recvCh    chan Message
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	mu        sync.Mutex
	dialDelay time.Duration
	maxDelay  time.Duration
	closed    bool
}

func NewTCPClient(addr string) *TCPClient {
	ctx, cancel := context.WithCancel(context.Background())
	return &TCPClient{
		addr:      addr,
		recvCh:    make(chan Message, 1024),
		ctx:       ctx,
		cancel:    cancel,
		dialDelay: 500 * time.Millisecond,
		maxDelay:  10 * time.Second,
	}
}

func (c *TCPClient) Start() {
	c.wg.Add(1)
	go c.run()
}

func (c *TCPClient) Stop() {
	c.cancel()
	c.mu.Lock()
	c.closed = true
	if c.conn != nil {
		c.conn.Close()
	}
	c.mu.Unlock()
	c.wg.Wait()
	close(c.recvCh)
}

// Message is a dynamic JSON message from MT5

func (c *TCPClient) run() {
	defer c.wg.Done()
	backoff := c.dialDelay

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
		}

		conn, err := net.Dial("tcp", c.addr)
		if err != nil {
			time.Sleep(backoff)
			if backoff < c.maxDelay {
				backoff *= 2
			}
			continue
		}

		backoff = c.dialDelay

		c.mu.Lock()
		c.conn = conn
		c.mu.Unlock()

		reader := bufio.NewReader(conn)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				_ = conn.Close()
				break
			}
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var msg Message
			if err := json.Unmarshal([]byte(line), &msg); err != nil {
				fmt.Printf("json unmarshal err: %v line=%q\n", err, line)
				continue
			}
			select {
			case c.recvCh <- msg:
			default:
				fmt.Println("recvCh full, dropping message")
			}
		}
	}
}

// Send writes a JSON-encoded command followed by CRLF
func (c *TCPClient) Send(cmd interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("client closed")
	}
	if c.conn == nil {
		return errors.New("not connected")
	}
	b, err := json.Marshal(cmd)
	if err != nil {
		return err
	}
	_, err = c.conn.Write(append(b, '\r', '\n'))
	return err
}

func (c *TCPClient) Recv() <-chan Message { return c.recvCh }
