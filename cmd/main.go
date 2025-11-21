package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/api"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/connector"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/worker"
)

func main() {

	// Connect to NATS
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatalf("nats connect: %v", err)
	}

	defer nc.Close()

	// Create connector to MT5 mock (default port 7777)
	tcpClient := connector.NewTCPClient("127.0.0.1:7777")
	tcpClient.Start()
	defer tcpClient.Stop()

	// Start worker that listens to NATS orders and uses connector
	w := worker.NewWorker(nc, tcpClient)
	if err := w.Start(); err != nil {
		log.Fatalf("worker start: %v", err)
	}
	defer w.Stop()

	// Start HTTP / WS API
	srv := api.NewServer(nc)
	go func() {
		if err := srv.Run(":8080"); err != nil {
			log.Fatalf("api server: %v", err)
		}
	}()

	// Forward messages received from connector into NATS subject `mt5.messages`
	go func() {
		for msg := range tcpClient.Recv() {
			// naive publish: encode as text
			bs, err := msg.ToJSON()
			if err != nil {
				fmt.Printf("tojson error: %v\n", err)
				continue
			}
			nc.Publish("mt5.messages", bs)
			// publish tick stream subject
			if _, ok := msg["SYMBOL"]; ok {
				nc.Publish("mt5.prices", bs)
			}
		}
	}()

	// wait for SIGINT
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	// graceful shutdown
	fmt.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = ctx
}
