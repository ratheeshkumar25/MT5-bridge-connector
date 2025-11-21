package main

import (
	"log"

	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app"
)

func main() {
	// Application entry point
	log.Printf("Bridge starting...for the Vertex to MT5 integration")
	if err := app.Run(); err != nil {
		log.Fatalf("bridge exited with error: %v", err)
	}
}
