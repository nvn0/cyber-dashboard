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

    "cyber-backend/config"
)

type GitHubRelease struct {
    TagName     string    `json:"tag_name"`
    Name        string    `json:"name"`
    Body        string    `json:"body"`
    HTMLURL     string    `json:"html_url"`
    PublishedAt time.Time `json:"published_at"`
    Prerelease  bool      `json:"prerelease"`
    Draft       bool      `json:"draft"`
}

type ReleaseCollector struct {
    client *http.Client
}

func NewReleaseCollector() *ReleaseCollector {
    return &ReleaseCollector{
        client: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

func (c *ReleaseCollector) Collect(ctx context.Context,db *sql.DB) error {
    for _, project := range config.ReleaseProjects {
        if err := ctx.Err(); err != nil {
            return err
        }

        if project.Source != "GitHub" {
            continue
        }

        fmt.Printf("[RELEASES] Checking %s\n", project.Name)

        releases, err := c.fetchReleases(ctx, project)
        if err != nil {
            fmt.Printf(
                "[RELEASES] Failed %s: %v\n",
                project.Name,
                err,
            )
            continue
        }

        count := 0

        for _, release := range releases {
            if release.Draft || release.PublishedAt.IsZero() {
                continue
            }

            name := strings.TrimSpace(release.Name)
            if name == "" {
                name = release.TagName
            }

            _, err := db.ExecContext(ctx, `
                INSERT INTO releases (
                    project,
                    version,
                    title,
                    description,
                    url,
                    published_at,
                    is_prerelease
                )
                VALUES (?, ?, ?, ?, ?, ?, ?)
                ON CONFLICT(url) DO UPDATE SET
                    version = excluded.version,
                    title = excluded.title,
                    description = excluded.description,
                    published_at = excluded.published_at,
                    is_prerelease = excluded.is_prerelease
            `,
                project.Name,
                release.TagName,
                name,
                release.Body,
                release.HTMLURL,
                release.PublishedAt.UTC(),
                release.Prerelease,
            )

            if err != nil {
                return fmt.Errorf("save release %s: %w", release.TagName, err)
            }

            count++
        }

        fmt.Printf("[RELEASES] %s: %d releases processed\n", project.Name, count)

        // Avoid making requests too quickly.
        timer := time.NewTimer(500 * time.Millisecond)

        select {
        case <-ctx.Done():
            timer.Stop()
            return ctx.Err()
        case <-timer.C:
        }
    }

    return nil
}

func (c *ReleaseCollector) fetchReleases(ctx context.Context, project config.ReleaseProject) ([]GitHubRelease, error) {
    url := fmt.Sprintf("%s/repos/%s/%s/releases?per_page=10", config.GitHubAPIURL, project.Owner, project.Repo)

    req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
    if err != nil {
        return nil, err
    }

    req.Header.Set("Accept", "application/vnd.github+json")
    req.Header.Set("User-Agent", "Pulse-Threat-Intel")

    resp, err := c.client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("GitHub returned HTTP %d for %s", resp.StatusCode, project.Name)
    }

    const maxResponseSize = 10 << 20

    body, err := io.ReadAll(
        io.LimitReader(resp.Body, maxResponseSize+1),
    )
    if err != nil {
        return nil, err
    }

    if len(body) > maxResponseSize {
        return nil, fmt.Errorf("GitHub response exceeds size limit")
    }

    var releases []GitHubRelease

    if err := json.Unmarshal(body, &releases); err != nil {
        return nil, fmt.Errorf("decode GitHub releases: %w", err)
    }

    return releases, nil
}
