package main




import (
	"context"
	"log"
	"net/http"
	"time"

	"cyber-backend/collectors"
	"cyber-backend/database"
	"cyber-backend/config"
)


func main() {
    dbPath := config.DATABASE_Path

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
            context.Background(),
            2*time.Minute,
        )
        defer cancel()

        if err := collector.Collect(ctx, db); err != nil {
            log.Printf("[CISA KEV] %v", err)
        }
    }()

    // Start NVD collector
    nvdCollector := collectors.NewNVDCollector()

    go func() {
        ctx := context.Background()

        // Initial enrichment
        if err := nvdCollector.Collect(ctx, db); err != nil {
            log.Printf("[NVD] Collection error: %v", err)
        }

        // Retry every 12 hours
        ticker := time.NewTicker(12 * time.Hour)
        defer ticker.Stop()

        for range ticker.C {
            if err := nvdCollector.Collect(ctx, db); err != nil {
                log.Printf("[NVD] Collection error: %v", err)
            }
        }
    }()

    // Start Releases collector
    releaseCollector := collectors.NewReleaseCollector()

    go func() {
        // Initial collection
        ctx, cancel := context.WithTimeout(
            context.Background(),
            5*time.Minute,
        )

        if err := releaseCollector.Collect(ctx, db); err != nil {
            log.Printf("[RELEASES] Collection failed: %v", err)
        }

        cancel()

        // Retry every 2 hours
        ticker := time.NewTicker(2 * time.Hour)
        defer ticker.Stop()

        for range ticker.C {
            ctx, cancel := context.WithTimeout(
                context.Background(),
                5*time.Minute,
            )

            if err := releaseCollector.Collect(ctx, db); err != nil {
                log.Printf("[RELEASES] Collection failed: %v", err)
            }

            cancel()
        }
    }()

    // Retry CISA KEV every 30 minutes
    go func() {
        ticker := time.NewTicker(30 * time.Minute)
        defer ticker.Stop()

        for range ticker.C {
            ctx, cancel := context.WithTimeout(
                context.Background(),
                2*time.Minute,
            )

            if err := collector.Collect(ctx, db); err != nil {
                log.Printf("[CISA KEV] %v", err)
            }

            cancel()
        }
    }()

    // Start HTTP server
    httpServer := &http.Server{
        Addr:              ":8080",
        Handler:           server.routes(),
        ReadHeaderTimeout: 5 * time.Second,
    }

    log.Println("Pulse Threat Intel API listening on :8080")

    log.Fatal(httpServer.ListenAndServe())
}
