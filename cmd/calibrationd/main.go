package main

import (
	"example.com/volcanic-calibration-coordinator/internal/api"
	"example.com/volcanic-calibration-coordinator/internal/catalog"
	"example.com/volcanic-calibration-coordinator/internal/store"
	"example.com/volcanic-calibration-coordinator/internal/workflow"
	"log"
	"net/http"
	"os"
)

func main() {
	address := os.Getenv("CALIBRATION_ADDR")
	if address == "" {
		address = "127.0.0.1:18081"
	}
	coordinator := workflow.NewCoordinator(store.NewMemory(), catalog.NewCatalog(), workflow.NewIDSource(), workflow.NewEventHub(), workflow.SystemClock{})
	server := api.NewServer(coordinator)
	log.Printf("volcanic calibration service listening on %s", address)
	if err := http.ListenAndServe(address, server.Handler()); err != nil {
		log.Fatal(err)
	}
}
