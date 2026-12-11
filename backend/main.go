package main

import (
	"encoding/json"
	"log"
	"math/rand/v2"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)


var startedAt = time.Now()

var totalRequests atomic.Uint64
var incomingRequests atomic.Uint64

type Point struct {
	Time  string  `json:"time"`
	Value float64 `json:"value"`
}

type Metrics struct {
	Timestamp      time.Time `json:"timestamp"`
	CPU            float64   `json:"cpu"`
	MemoryUsed     float64   `json:"memoryUsed"`
	MemoryTotal    float64   `json:"memoryTotal"`
	DiskUsed       float64   `json:"diskUsed"`
	DiskTotal      float64   `json:"diskTotal"`
	NetworkInMbps  float64   `json:"networkInMbps"`
	NetworkOutMbps float64   `json:"networkOutMbps"`
	RequestsPerSec float64   `json:"requestsPerSec"`
	TotalRequests  uint64    `json:"totalRequests"`
	IncomingNow    uint64    `json:"incomingNow"`
	UptimeSeconds  int64     `json:"uptimeSeconds"`

	CPUHistory     []Point `json:"cpuHistory"`
	NetworkHistory []Point `json:"networkHistory"`
	RequestHistory []Point `json:"requestHistory"`
}

var (
	mu      sync.RWMutex
	metrics Metrics
)

// Hardcoded sample values.

var cpuSamples = []float64{
	23.5, 31.2, 45.8, 38.1,
	52.4, 67.2, 41.5, 29.8,
	74.3, 56.1, 34.7, 48.9,
}

var memorySamples = []float64{
	6.2, 6.8, 7.1, 7.5,
	8.0, 7.4, 6.9, 8.3,
	7.8, 6.5, 7.2, 8.1,
}

var diskSamples = []float64{
	318.1, 318.2, 318.3, 318.4,
	318.5, 318.6, 318.7, 318.8,
}

var networkInSamples = []float64{
	12.5, 24.8, 42.1, 56.3,
	31.7, 68.2, 45.9, 19.4,
	82.1, 37.5, 61.3, 28.6,
}

var networkOutSamples = []float64{
	5.2, 12.8, 18.4, 25.1,
	14.3, 32.6, 21.7, 9.5,
	28.2, 16.4, 11.3, 23.8,
}

var requestSamples = []float64{
	12, 18, 24, 31,
	45, 38, 27, 52,
	41, 19, 34, 28,
}

// Pick a random value from a sample list.

func pick(samples []float64) float64 {
	return samples[rand.IntN(len(samples))]
}

func round(v float64) float64 {
	return float64(int(v*10+0.5)) / 10
}

// Initialize dashboard with historical data.

func initializeMetrics() {
	mu.Lock()
	defer mu.Unlock()

	metrics.MemoryTotal = 16
	metrics.DiskTotal = 512

	for i := 23; i >= 0; i-- {
		t := time.Now().Add(-time.Duration(i) * time.Minute)

		cpu := pick(cpuSamples)
		network := pick(networkInSamples)
		requests := pick(requestSamples)

		metrics.CPUHistory = append(metrics.CPUHistory, Point{
			Time:  t.Format("15:04"),
			Value: cpu,
		})

		metrics.NetworkHistory = append(metrics.NetworkHistory, Point{
			Time:  t.Format("15:04"),
			Value: network,
		})

		metrics.RequestHistory = append(metrics.RequestHistory, Point{
			Time:  t.Format("15:04"),
			Value: requests,
		})
	}

	updateMetricsLocked()
}

// Generate a new set of metrics every 2.5 seconds.

func updateMetricsLocked() {
	now := time.Now()

	metrics.Timestamp = now
	metrics.CPU = pick(cpuSamples)
	metrics.MemoryUsed = pick(memorySamples)
	metrics.DiskUsed = pick(diskSamples)

	metrics.NetworkInMbps = pick(networkInSamples)
	metrics.NetworkOutMbps = pick(networkOutSamples)
	metrics.RequestsPerSec = pick(requestSamples)

	metrics.TotalRequests = totalRequests.Load()
	metrics.IncomingNow = incomingRequests.Load()
	metrics.UptimeSeconds = int64(time.Since(startedAt).Seconds())

	metrics.CPUHistory = append(metrics.CPUHistory, Point{
		Time:  now.Format("15:04:05"),
		Value: metrics.CPU,
	})

	metrics.NetworkHistory = append(metrics.NetworkHistory, Point{
		Time:  now.Format("15:04:05"),
		Value: metrics.NetworkInMbps,
	})

	metrics.RequestHistory = append(metrics.RequestHistory, Point{
		Time:  now.Format("15:04:05"),
		Value: metrics.RequestsPerSec,
	})

	// Keep only the last 24 samples.

	metrics.CPUHistory = trimHistory(metrics.CPUHistory)
	metrics.NetworkHistory = trimHistory(metrics.NetworkHistory)
	metrics.RequestHistory = trimHistory(metrics.RequestHistory)
}

func trimHistory(points []Point) []Point {
	if len(points) > 24 {
		return points[len(points)-24:]
	}

	return points
}

func updateLoop() {
	ticker := time.NewTicker(2500 * time.Millisecond)
	defer ticker.Stop()

	for range ticker.C {
		mu.Lock()
		updateMetricsLocked()
		mu.Unlock()
	}
}

// HTTP handlers.

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"status":  "ok",
		"service": "ops-dashboard-api",
		"time":    time.Now(),
	})
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	mu.RLock()

	snapshot := metrics
	snapshot.CPUHistory = append([]Point(nil), metrics.CPUHistory...)
	snapshot.NetworkHistory = append([]Point(nil), metrics.NetworkHistory...)
	snapshot.RequestHistory = append([]Point(nil), metrics.RequestHistory...)

	mu.RUnlock()

	snapshot.TotalRequests = totalRequests.Load()
	snapshot.IncomingNow = incomingRequests.Load()
	snapshot.UptimeSeconds = int64(time.Since(startedAt).Seconds())

	writeJSON(w, snapshot)
}

func trafficHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"totalRequests": totalRequests.Load(),
		"incomingNow":   incomingRequests.Load(),
		"uptimeSeconds": int64(time.Since(startedAt).Seconds()),
	})
}

// Count incoming HTTP requests.

func requestMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		totalRequests.Add(1)
		incomingRequests.Add(1)

		defer incomingRequests.Add(^uint64(0))

		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	if err := json.NewEncoder(w).Encode(value); err != nil {
		http.Error(
			w,
			strconv.Quote(err.Error()),
			http.StatusInternalServerError,
		)
	}
}


func main() {
    initializeMetrics()
    go updateLoop()

    mux := http.NewServeMux()

    mux.HandleFunc("GET /api/health", healthHandler)
    mux.HandleFunc("GET /api/metrics", metricsHandler)
    mux.HandleFunc("GET /api/traffic", trafficHandler)

    server := &http.Server{
        Addr:              ":8080",
        Handler:           requestMiddleware(mux),
        ReadHeaderTimeout: 5 * time.Second,
    }

    log.Println("Pulse Dashboard API listening on :8080")

    log.Fatal(server.ListenAndServe())
}
