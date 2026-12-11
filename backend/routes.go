package main

import "net/http"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("GET /api/health", s.health)

	// Overview
	mux.HandleFunc("GET /api/overview", s.overview)

	// Vulnerabilities
	mux.HandleFunc("GET /api/vulnerabilities", s.vulnerabilities)

	// Sources
	mux.HandleFunc("GET /api/sources", s.sources)

	mux.HandleFunc("/api/releases", s.releases)

	return mux
}
