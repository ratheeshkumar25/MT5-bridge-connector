package main

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"

	"github.com/gorilla/websocket"
)

func main() {
	// Get token from command line argument
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run test_vertex_ws.go <bearer_token>")
		fmt.Println("\nFirst, login to get token:")
		fmt.Println(`curl -X POST https://api.hybridsolutions.com:8081/api/Login/Login \
  -H "Content-Type: application/json" \
  -d '{"username":"DEMO","password":"1234"}'`)
		os.Exit(1)
	}

	token := os.Args[1]
	wsURL := "wss://api.hybridsolutions.com:2083/ws"

	fmt.Printf("Connecting to: %s\n", wsURL)
	fmt.Printf("Using token: %s...\n", token[:20])

	// Setup headers with Bearer token
	headers := http.Header{}
	headers.Add("Authorization", "Bearer "+token)

	// Skip TLS verification for testing (remove in production)
	dialer := websocket.Dialer{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	// Connect to WebSocket
	conn, resp, err := dialer.Dial(wsURL, headers)
	if err != nil {
		log.Fatalf("WebSocket dial error: %v\nResponse: %+v", err, resp)
	}
	defer conn.Close()

	fmt.Println("✓ Connected successfully!")
	fmt.Println("\n=== Listening for messages (Press Ctrl+C to stop) ===\n")

	// Channel for interrupt signal
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	// Channel for messages
	done := make(chan struct{})

	// Read messages
	go func() {
		defer close(done)
		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				log.Println("Read error:", err)
				return
			}

			fmt.Printf("[%s] Message Type: %d\n", getCurrentTime(), messageType)

			// Try to pretty-print as JSON
			var jsonData interface{}
			if err := json.Unmarshal(message, &jsonData); err == nil {
				prettyJSON, _ := json.MarshalIndent(jsonData, "", "  ")
				fmt.Printf("JSON: %s\n\n", string(prettyJSON))
			} else {
				fmt.Printf("Raw: %s\n\n", string(message))
			}
		}
	}()

	// Wait for interrupt
	<-interrupt
	fmt.Println("\n\nInterrupt received, closing connection...")

	// Close connection gracefully
	err = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	if err != nil {
		log.Println("Write close error:", err)
		return
	}

	<-done
	fmt.Println("Connection closed.")
}

func getCurrentTime() string {
	return fmt.Sprintf("%s", os.Args[0]) // Placeholder
}
