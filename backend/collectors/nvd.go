
package collectors

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"cyber-backend/config"
)

type NVDCollector struct {
	client *http.Client
	apiKey string
}

func NewNVDCollector() *NVDCollector {
	return &NVDCollector{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		apiKey: os.Getenv("NVD_API_KEY"),
	}
}

// NVD API response

type NVDResponse struct {
	Vulnerabilities []NVDVulnerability `json:"vulnerabilities"`
}

type NVDVulnerability struct {
	CVE NVDCVE `json:"cve"`
}

type NVDCVE struct {
	ID           string       `json:"id"`
	Published    string       `json:"published"`
	LastModified string       `json:"lastModified"`
	Descriptions []Description `json:"descriptions"`
	Metrics      NVDMetrics   `json:"metrics"`
	Weaknesses   []NVDWeakness `json:"weaknesses"`
}

type Description struct {
	Lang  string `json:"lang"`
	Value string `json:"value"`
}

type NVDMetrics struct {
	CVSS40 []CVSSMetric `json:"cvssMetricV40"`
	CVSS31 []CVSSMetric `json:"cvssMetricV31"`
	CVSS30 []CVSSMetric `json:"cvssMetricV30"`
	CVSS2  []CVSSMetric `json:"cvssMetricV2"`
}

type CVSSMetric struct {
	Type     string   `json:"type"`
	CVSSData CVSSData `json:"cvssData"`
}

type CVSSData struct {
	Version      string  `json:"version"`
	VectorString string  `json:"vectorString"`
	BaseScore    float64 `json:"baseScore"`
	BaseSeverity string  `json:"baseSeverity"`
}

type NVDWeakness struct {
	Description []Description `json:"description"`
}

// Collect enriches existing vulnerabilities.

func (c *NVDCollector) Collect(
	ctx context.Context,
	db *sql.DB,
) error {

	rows, err := db.QueryContext(ctx, `
		SELECT cve_id
		FROM vulnerabilities
		WHERE nvd_checked_at IS NULL
		ORDER BY cve_id
	`)

	if err != nil {
		return fmt.Errorf("query pending CVEs: %w", err)
	}

	var cveIDs []string

	for rows.Next() {
		var id string

		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}

		cveIDs = append(cveIDs, id)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}

	rows.Close()

	fmt.Printf("[NVD] %d CVEs pending enrichment\n", len(cveIDs))

	for i, id := range cveIDs {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := c.enrich(ctx, db, id); err != nil {
			fmt.Printf("[NVD] Failed %s: %v\n", id, err)
			continue
		}

		fmt.Printf("[NVD] [%d/%d] Enriched %s\n", i+1, len(cveIDs), id)

		// Respect the NVD API rate limit.
		// Without an API key, use a conservative delay.
		if i < len(cveIDs)-1 {
			delay := 6 * time.Second

			if c.apiKey != "" {
				delay = 700 * time.Millisecond
			}

			timer := time.NewTimer(delay)

			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}

	return nil
}

func (c *NVDCollector) enrich(
	ctx context.Context,
	db *sql.DB,
	cveID string,
) error {

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		config.NVD_API_URL+"?cveId="+cveID,
		nil,
	)

	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/json")

	if c.apiKey != "" {
		req.Header.Set("apiKey", c.apiKey)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("NVD rate limit exceeded")
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("NVD returned HTTP %d", resp.StatusCode)
	}

	const maxResponseSize = 5 << 20

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return err
	}

	if len(body) > maxResponseSize {
		return fmt.Errorf("NVD response exceeds size limit")
	}

	var result NVDResponse

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("decode NVD response: %w", err)
	}

	// No record found: mark as checked to avoid repeated requests.
	if len(result.Vulnerabilities) == 0 {
		_, err = db.ExecContext(ctx, `
			UPDATE vulnerabilities
			SET nvd_checked_at = CURRENT_TIMESTAMP
			WHERE cve_id = ?
		`, cveID)

		return err
	}

	v := result.Vulnerabilities[0].CVE

	score, version, severity, vector := extractCVSS(v.Metrics)
	description := extractDescription(v.Descriptions)
	cwe := extractCWE(v.Weaknesses)

	_, err = db.ExecContext(ctx, `
		UPDATE vulnerabilities
		SET
			description = CASE
				WHEN ? != '' THEN ?
				ELSE description
			END,
			cvss_score = COALESCE(?, cvss_score),
			cvss_version = COALESCE(?, cvss_version),
			cvss_vector = COALESCE(?, cvss_vector),
			severity = COALESCE(?, severity),
			published_at = COALESCE(?, published_at),
			modified_at = COALESCE(?, modified_at),
			cwe = COALESCE(?, cwe),
			nvd_checked_at = CURRENT_TIMESTAMP,
			updated_at = CURRENT_TIMESTAMP
		WHERE cve_id = ?
	`,
		description,
		description,
		score,
		version,
		vector,
		severity,
		nullable(v.Published),
		nullable(v.LastModified),
		nullable(cwe),
		cveID,
	)

	if err != nil {
		return fmt.Errorf("update %s: %w", cveID, err)
	}

	return nil
}

// Extract the best available CVSS version.

func extractCVSS(m NVDMetrics) (
	*float64,
	*string,
	*string,
	*string,
) {

	versions := []struct {
		version string
		metrics []CVSSMetric
	}{
		{"4.0", m.CVSS40},
		{"3.1", m.CVSS31},
		{"3.0", m.CVSS30},
		{"2.0", m.CVSS2},
	}

	for _, group := range versions {
		if len(group.metrics) == 0 {
			continue
		}

		metric := group.metrics[0].CVSSData

		score := metric.BaseScore
		version := metric.Version
		vector := metric.VectorString

		var severity string

		if metric.BaseSeverity != "" {
			severity = metric.BaseSeverity
		} else {
			severity = severityFromScore(score, group.version)
		}

		return &score, &version, &severity, &vector
	}

	return nil, nil, nil, nil
}

func severityFromScore(score float64, version string) string {
	if version == "2.0" {
		switch {
		case score >= 7:
			return "HIGH"
		case score >= 4:
			return "MEDIUM"
		default:
			return "LOW"
		}
	}

	switch {
	case score >= 9:
		return "CRITICAL"
	case score >= 7:
		return "HIGH"
	case score >= 4:
		return "MEDIUM"
	case score > 0:
		return "LOW"
	default:
		return "NONE"
	}
}

func extractDescription(descriptions []Description) string {
	for _, d := range descriptions {
		if d.Lang == "en" {
			return d.Value
		}
	}

	return ""
}

func extractCWE(weaknesses []NVDWeakness) string {
	var result []string

	for _, weakness := range weaknesses {
		for _, d := range weakness.Description {
			if d.Lang == "en" && strings.HasPrefix(d.Value, "CWE-") {
				result = append(result, d.Value)
			}
		}
	}

	return strings.Join(result, ",")
}

func nullable(value string) any {
	if value == "" {
		return nil
	}

	return value
}
