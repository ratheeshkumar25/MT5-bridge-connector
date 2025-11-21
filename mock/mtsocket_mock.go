package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"time"
)

// Write response with 4-byte frame header
func frame(payload []byte) []byte {
	buf := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(buf[:4], uint32(len(payload)))
	copy(buf[4:], payload)
	return buf
}

func main() {
	addr := "0.0.0.0:7000" // IMPORTANT — allow host & Docker reachability

	fmt.Println("Stable MTsocket mock server running on", addr)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		panic(err)
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("accept error:", err)
			continue
		}
		fmt.Println("client connected:", conn.RemoteAddr())
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer func() {
		fmt.Println("client disconnected:", conn.RemoteAddr())
		_ = conn.Close()
	}()

	for {
		// ========== READ HEADER SAFELY ==========
		header := make([]byte, 4)
		_, err := io.ReadFull(conn, header)
		if err != nil {
			fmt.Println("header read error:", err)
			return
		}

		size := binary.BigEndian.Uint32(header)
		if size == 0 || size > 10*1024*1024 {
			fmt.Println("frame size invalid:", size)
			return
		}

		// ========== READ PAYLOAD SAFELY ==========
		payload := make([]byte, size)
		_, err = io.ReadFull(conn, payload)
		if err != nil {
			fmt.Println("payload read error:", err)
			return
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(payload, &msg); err != nil {
			fmt.Println("invalid JSON:", err)
			continue
		}

		msgType := msg["type"].(string)
		reqID := msg["req_id"].(string)

		fmt.Println("Received:", msg)

		// ========== HANDLE MESSAGE TYPES ==========
		switch msgType {
		case "ping":
			pong := map[string]interface{}{
				"req_id": reqID,
				"type":   "pong",
				"ts":     time.Now().UTC().Format(time.RFC3339Nano),
			}
			conn.Write(frame(jsonBytes(pong)))

		case "order":
			ack := map[string]interface{}{
				"req_id":       reqID,
				"type":         "ack",
				"status":       "ack",
				"mt5_order_id": fmt.Sprintf("ORD-%d", time.Now().UnixNano()),
				"ts":           time.Now().UTC().Format(time.RFC3339Nano),
			}
			conn.Write(frame(jsonBytes(ack)))

			// async fill after 2 seconds
			go func() {
				time.Sleep(2 * time.Second)
				fill := map[string]interface{}{
					"req_id": reqID,
					"type":   "fill",
					"status": "filled",
					"body": map[string]interface{}{
						"price":  1.23456,
						"profit": 8.88,
					},
					"ts": time.Now().UTC().Format(time.RFC3339Nano),
				}
				conn.Write(frame(jsonBytes(fill)))
			}()
		}
	}
}

func jsonBytes(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}
