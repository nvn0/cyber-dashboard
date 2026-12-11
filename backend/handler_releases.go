package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strings"
)

type Release struct {
    Project       string `json:"project"`
    Version       string `json:"version"`
    Title         string `json:"title"`
    Description   string `json:"description"`
    URL           string `json:"url"`
    PublishedAt   string `json:"publishedAt"`
    IsPrerelease  bool   `json:"isPrerelease"`
}

func (s *Server) releases(w http.ResponseWriter, r *http.Request) {
    limit := 50

    if value := r.URL.Query().Get("limit"); value != "" {
        var n int
        if _, err := fmt.Sscanf(value, "%d", &n); err != nil || n < 1 || n > 100 {
            http.Error(w, "invalid limit (1-100)", http.StatusBadRequest)
            return
        }
        limit = n
    }

    project := strings.TrimSpace(r.URL.Query().Get("project"))

    query := `
        SELECT
            project,
            version,
            title,
            description,
            url,
            COALESCE(CAST(published_at AS TEXT), ''),
            is_prerelease
        FROM releases
        WHERE (? = '' OR project LIKE ?)
        ORDER BY published_at DESC NULLS LAST
        LIMIT ?
    `

    pattern := "%" + project + "%"

    rows, err := s.db.QueryContext(r.Context(), query, project, pattern, limit)
    if err != nil {
        http.Error(w, "database query failed", http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    result := []Release{}

    for rows.Next() {
        var release Release

        if err := rows.Scan(
            &release.Project,
            &release.Version,
            &release.Title,
            &release.Description,
            &release.URL,
            &release.PublishedAt,
            &release.IsPrerelease,
        ); err != nil {
            http.Error(w, "database scan failed", http.StatusInternalServerError)
            return
        }

        result = append(result, release)
    }

    if err := rows.Err(); err != nil {
        http.Error(w, "database iteration failed", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(result)
}
