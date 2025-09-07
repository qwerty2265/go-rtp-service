package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	var port int
	var rtpValue float64

	flag.IntVar(&port, "port", 64333, "HTTP server port")
	flag.Float64Var(&rtpValue, "rtp", 0.95, "Target RTP value (0, 1.0]")
	flag.Parse()

	if rtpValue <= 0 || rtpValue > 1.0 {
		log.Fatalf("Invalid rtp value: %.2f. Must be in (0, 1.0]", rtpValue)
	}

	service := NewMultiplierService(rtpValue)
	handler := NewHandler(service)
	router := handler.RegisterRoutes()

	addr := fmt.Sprintf(":%d", port)
	log.Printf("Starting server on %s with target rtp: %.2f", addr, rtpValue)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
