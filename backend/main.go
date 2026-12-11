
package main

import (
	"context"
    "database/sql"
    "encoding/json"
    "log"
    "net/http"
    "os"
    "time"

    "cyber-backend/database"
    "cyber-backend/collectors"
)

type Server struct {
    db *sql.DB
}

type HealthResponse struct {
    Status  string `json:"status"`
    Service string `json:"service"`
    Time    string `json:"time"`
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
    if err := s.db.PingContext(r.Context()); err != nil {
        http.Error(w, "database unavailable", http.StatusServiceUnavailable)
        return
    }

    respond(w, http.StatusOK, HealthResponse{
        Status:  "ok",
        Service: "cyberdash-backend-threat-intel",
        Time:    time.Now().UTC().Format(time.RFC3339),
    })
}

func (s *Server) overview(w http.ResponseWriter, r *http.Request) {
    var vulnerabilities, exploited, news, releases int

    queries := []struct {
        query string
        dest  *int
    }{
        {"SELECT COUNT(*) FROM vulnerabilities", &vulnerabilities},
        {"SELECT COUNT(*) FROM vulnerabilities WHERE exploited = TRUE", &exploited},
        {"SELECT COUNT(*) FROM news", &news},
        {"SELECT COUNT(*) FROM releases", &releases},
    }

    for _, q := range queries {
        if err := s.db.QueryRowContext(r.Context(), q.query).Scan(q.dest); err != nil {
            http.Error(w, "database query failed", http.StatusInternalServerError)
            return
        }
    }

    respond(w, http.StatusOK, map[string]int{
        "vulnerabilities": vulnerabilities,
        "exploited":       exploited,
        "news":            news,
        "releases":        releases,
    })
}

func (s *Server) sources(w http.ResponseWriter, r *http.Request) {
    rows, err := s.db.QueryContext(r.Context(), `
        SELECT name, status, last_checked, last_success,
               last_error, items_collected
        FROM sources
        ORDER BY name
    `)
    if err != nil {
        http.Error(w, "database query failed", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    type Source struct {
        Name           string     `json:"name"`
        Status         string     `json:"status"`
        LastChecked    *time.Time `json:"lastChecked"`
        LastSuccess    *time.Time `json:"lastSuccess"`
        LastError      string     `json:"lastError"`
        ItemsCollected int        `json:"itemsCollected"`
    }

    result := []Source{}

    for rows.Next() {
        var source Source

        if err := rows.Scan(
            &source.Name,
            &source.Status,
            &source.LastChecked,
            &source.LastSuccess,
            &source.LastError,
            &source.ItemsCollected,
        ); err != nil {
            http.Error(w, "database scan failed", http.StatusInternalServerError)
            return
        }

        result = append(result, source)
    }

    if err := rows.Err(); err != nil {
        http.Error(w, "database iteration failed", http.StatusInternalServerError)
        return
    }

    respond(w, http.StatusOK, result)
}

func respond(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-store")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}


func main() {
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = "/data/threat-intel.db"
	}

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	server := &Server{db: db}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", server.health)
	mux.HandleFunc("GET /api/overview", server.overview)
	mux.HandleFunc("GET /api/sources", server.sources)

	httpServer := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	collector := collectors.NewCISACollector()

	// Initial collection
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

	// Periodic collection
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

	log.Println("Pulse Threat Intel API listening on :8080")

	log.Fatal(httpServer.ListenAndServe())
}
