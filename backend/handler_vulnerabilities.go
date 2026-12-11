package main


// le dados do sqlite e para enviar para o front-end

import (
    "encoding/json"
    "net/http"
    "strings"
    "fmt"
    "log"
)

type Vulnerability struct {
    CVEID       string   `json:"cveId"`
    Description string   `json:"description"`
    Severity    string   `json:"severity"`
    CVSSScore   *float64 `json:"cvssScore"`
    CVSSVersion string   `json:"cvssVersion"`
    CVSSVector  string   `json:"cvssVector"`
    Exploited   bool     `json:"exploited"`
    PublishedAt string   `json:"publishedAt"`
    ModifiedAt  string   `json:"modifiedAt"`
    CWE         string   `json:"cwe"`
    Source      string   `json:"source"`
    Reference   string   `json:"reference"`
    Vendor      string   `json:"vendor"`
    Product     string   `json:"product"`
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
            v.cvss_score,
            COALESCE(v.cvss_version, ''),
            COALESCE(v.cvss_vector, ''),
            v.exploited,
            COALESCE(CAST(v.published_at AS TEXT), ''),
            COALESCE(CAST(v.modified_at AS TEXT), ''),
            COALESCE(v.cwe, ''),
            v.source,
            COALESCE(v.reference_url, ''),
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

    query += " ORDER BY v.published_at DESC NULLS LAST, v.cve_id DESC LIMIT ?"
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
            &v.CVSSScore,
            &v.CVSSVersion,
            &v.CVSSVector,
            &v.Exploited,
            &v.PublishedAt,
            &v.ModifiedAt,
            &v.CWE,
            &v.Source,
            &v.Reference,
            &v.Vendor,
            &v.Product,
        )

        if err != nil {
            log.Printf("[API] Scan failed at row %d (CVE: %s): %v", len(result)+1, v.CVEID, err)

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
