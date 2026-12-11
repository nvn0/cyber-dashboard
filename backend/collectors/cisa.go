package collectors

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const cisaKEVURL = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"

type KEVCatalog struct {
	CatalogVersion string          `json:"catalogVersion"`
	DateReleased   string          `json:"dateReleased"`
	Count          int             `json:"count"`
	Vulnerabilities []KEVVulnerability `json:"vulnerabilities"`
}

type KEVVulnerability struct {
	CVEID                      string   `json:"cveID"`
	VendorProject              string   `json:"vendorProject"`
	Product                    string   `json:"product"`
	VulnerabilityName          string   `json:"vulnerabilityName"`
	DateAdded                  string   `json:"dateAdded"`
	ShortDescription           string   `json:"shortDescription"`
	RequiredAction             string   `json:"requiredAction"`
	DueDate                    string   `json:"dueDate"`
	KnownRansomwareCampaignUse string   `json:"knownRansomwareCampaignUse"`
	ForensicTriage              string   `json:"forensicTriage"`
	Notes                       string   `json:"notes"`
	CWEs                        []string `json:"cwes"`
}

type CISACollector struct {
	client *http.Client
	url    string
}

func NewCISACollector() *CISACollector {
	return &CISACollector{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		url: cisaKEVURL,
	}
}

func (c *CISACollector) Collect(ctx context.Context, db *sql.DB) (retErr error) {
	started := time.Now()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.url,
		nil,
	)
	if err != nil {
		return c.recordFailure(db, err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Pulse-Threat-Intel/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return c.recordFailure(db, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.recordFailure(
			db,
			fmt.Errorf("CISA returned HTTP %d", resp.StatusCode),
		)
	}

	const maxResponseSize = 20 << 20 // 20 MiB

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize+1))
	if err != nil {
		return c.recordFailure(db, err)
	}

	if len(body) > maxResponseSize {
		return c.recordFailure(db, fmt.Errorf("CISA response exceeds size limit"))
	}

	var catalog KEVCatalog

	if err := json.Unmarshal(body, &catalog); err != nil {
		return c.recordFailure(db, fmt.Errorf("decode CISA JSON: %w", err))
	}

	if catalog.CatalogVersion == "" || catalog.Count != len(catalog.Vulnerabilities) {
		return c.recordFailure(db, fmt.Errorf(
			"invalid catalog: version=%q count=%d entries=%d",
			catalog.CatalogVersion,
			catalog.Count,
			len(catalog.Vulnerabilities),
		))
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
    return c.recordFailure(db, err)
	}

	defer func() {
    _ = tx.Rollback()

    if retErr != nil {
        retErr = c.recordFailure(db, retErr)
    }
	}()

	for _, vuln := range catalog.Vulnerabilities {
		if !strings.HasPrefix(vuln.CVEID, "CVE-") ||
			vuln.VendorProject == "" ||
			vuln.Product == "" ||
			vuln.ShortDescription == "" {
			return c.recordFailure(db, fmt.Errorf(
				"invalid vulnerability entry: %s",
				vuln.CVEID,
			))
		}

		dateAdded, err := time.Parse("2006-01-02", vuln.DateAdded)
		if err != nil {
			return c.recordFailure(db, fmt.Errorf(
				"invalid dateAdded for %s: %w",
				vuln.CVEID, err,
			))
		}

		dueDate, err := time.Parse("2006-01-02", vuln.DueDate)
		if err != nil {
			return fmt.Errorf("invalid vulnerability entry: %s", vuln.CVEID)
		}

		cwes, err := json.Marshal(vuln.CWEs)
		if err != nil {
			return c.recordFailure(db, err)
		}

		referenceURL := "https://www.cve.org/CVERecord?id=" + vuln.CVEID

		_, err = tx.ExecContext(ctx, `
			INSERT INTO vulnerabilities (
				cve_id,
				description,
				severity,
				exploited,
				published_at,
				source,
				reference_url
			)
			VALUES (?, ?, 'UNKNOWN', TRUE, ?, 'cisa-kev', ?)
			ON CONFLICT(cve_id) DO UPDATE SET
				exploited = TRUE,
				updated_at = CURRENT_TIMESTAMP
		`,
			vuln.CVEID,
			vuln.ShortDescription,
			dateAdded,
			referenceURL,
		)
		if err != nil {
			return fmt.Errorf("save vulnerability %s: %w", vuln.CVEID, err)
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO kev_entries (
				cve_id,
				vendor_project,
				product,
				vulnerability_name,
				date_added,
				required_action,
				due_date,
				ransomware_use,
				forensic_triage,
				notes,
				cwes
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(cve_id) DO UPDATE SET
				vendor_project = excluded.vendor_project,
				product = excluded.product,
				vulnerability_name = excluded.vulnerability_name,
				date_added = excluded.date_added,
				required_action = excluded.required_action,
				due_date = excluded.due_date,
				ransomware_use = excluded.ransomware_use,
				forensic_triage = excluded.forensic_triage,
				notes = excluded.notes,
				cwes = excluded.cwes,
				updated_at = CURRENT_TIMESTAMP
		`,
			vuln.CVEID,
			vuln.VendorProject,
			vuln.Product,
			vuln.VulnerabilityName,
			dateAdded,
			vuln.RequiredAction,
			dueDate,
			vuln.KnownRansomwareCampaignUse,
			vuln.ForensicTriage,
			vuln.Notes,
			string(cwes),
		)
		if err != nil {
			return fmt.Errorf("save KEV metadata %s: %w", vuln.CVEID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return c.recordFailure(db, fmt.Errorf("commit KEV transaction: %w", err))
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO sources (
			name, status, last_checked, last_success,
			last_error, items_collected
		)
		VALUES ('CISA KEV', 'ok', CURRENT_TIMESTAMP,
			CURRENT_TIMESTAMP, '', ?)
		ON CONFLICT(name) DO UPDATE SET
			status = 'ok',
			last_checked = CURRENT_TIMESTAMP,
			last_success = CURRENT_TIMESTAMP,
			last_error = '',
			items_collected = excluded.items_collected
	`, len(catalog.Vulnerabilities))

	if err != nil {
		return fmt.Errorf("update CISA source status: %w", err)
	}

	fmt.Printf(
		"[CISA KEV] Catalog %s: %d vulnerabilities processed in %s\n",
		catalog.CatalogVersion,
		len(catalog.Vulnerabilities),
		time.Since(started).Round(time.Millisecond),
	)

	return nil
}

func (c *CISACollector) recordFailure(db *sql.DB, cause error) error {
	_, dbErr := db.Exec(`
		INSERT INTO sources (
			name, status, last_checked, last_error
		)
		VALUES ('CISA KEV', 'error', CURRENT_TIMESTAMP, ?)
		ON CONFLICT(name) DO UPDATE SET
			status = 'error',
			last_checked = CURRENT_TIMESTAMP,
			last_error = excluded.last_error
	`, cause.Error())

	if dbErr != nil {
		return fmt.Errorf("CISA collection failed: %w (also failed to update source status: %v)", cause, dbErr)
	}

	return fmt.Errorf("CISA collection failed: %w", cause)
}
