package main

import (
    "encoding/json"
    "net/http"
    "strings"
    "fmt"
)

type Vulnerability struct {
    CVEID       string `json:"cveId"`
    Description string `json:"description"`
    Severity    string `json:"severity"`
    Exploited   bool   `json:"exploited"`
    PublishedAt string `json:"publishedAt"`
    Source      string `json:"source"`
    Reference   string `json:"reference"`
    Vendor      string `json:"vendor"`
    Product     string `json:"product"`
}

func (s *Server) vulnerabilities(w http.ResponseWriter, r *http.Request) {
    limit := 50

    if value := r.URL.Query().Get("limit"); value != "" {
        var n int
        if _, err := fmt.Sscanf(value, "%d", &n); err != nil || n < 1 || n > 100 {
            http.Error(w, "invalid limit (1-100)", http.StatusBadRequest)
            return
        }
        limit = n
    }

    search := strings.TrimSpace(r.URL.Query().Get("search"))
    exploitedOnly := r.URL.Query().Get("exploited") == "true"

    query := `
        SELECT
            v.cve_id,
            v.description,
            v.severity,
            v.exploited,
            COALESCE(CAST(v.published_at AS TEXT), ''),
            v.source,
            v.reference_url,
            COALESCE(k.vendor_project, ''),
            COALESCE(k.product, '')
        FROM vulnerabilities v
        LEFT JOIN kev_entries k ON k.cve_id = v.cve_id
        WHERE (
            ? = ''
            OR v.cve_id LIKE ?
            OR v.description LIKE ?
            OR k.vendor_project LIKE ?
            OR k.product LIKE ?
        )
    `

    pattern := "%" + search + "%"

    args := []any{
        search,
        pattern,
        pattern,
        pattern,
        pattern,
    }

    if exploitedOnly {
        query += " AND v.exploited = TRUE"
    }

    query += " ORDER BY v.published_at DESC LIMIT ?"
    args = append(args, limit)

    rows, err := s.db.QueryContext(r.Context(), query, args...)
    if err != nil {
        http.Error(w, "database query failed", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    result := []Vulnerability{}

    for rows.Next() {
        var v Vulnerability

        err := rows.Scan(
            &v.CVEID,
            &v.Description,
            &v.Severity,
            &v.Exploited,
            &v.PublishedAt,
            &v.Source,
            &v.Reference,
            &v.Vendor,
            &v.Product,
        )

        if err != nil {
            http.Error(w, "database scan failed", http.StatusInternalServerError)
            return
        }

        result = append(result, v)
    }

    if err := rows.Err(); err != nil {
        http.Error(w, "database iteration failed", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}
