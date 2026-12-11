package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"cyber-backend/collectors"
	"cyber-backend/database"
)

func main() {
	dbPath := "/data/threat-intel.db"

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	server := &Server{db: db}

	// Start CISA collector
	collector := collectors.NewCISACollector()

	go func() {
		ctx, cancel := context.WithTimeout(
			context.Background(), 2*time.Minute,
		)
		defer cancel()

		if err := collector.Collect(ctx, db); err != nil {
			log.Printf("[CISA KEV] %v", err)
		}
	}()

	go func() {
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			ctx, cancel := context.WithTimeout(
				context.Background(), 2*time.Minute,
			)

			if err := collector.Collect(ctx, db); err != nil {
				log.Printf("[CISA KEV] %v", err)
			}

			cancel()
		}
	}()

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           server.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Pulse Threat Intel API listening on :8080")

	log.Fatal(httpServer.ListenAndServe())
}
