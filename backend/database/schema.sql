
PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS vulnerabilities (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    cve_id          TEXT NOT NULL UNIQUE,
    description     TEXT NOT NULL DEFAULT '',
    severity        TEXT NOT NULL DEFAULT 'UNKNOWN',
    cvss_score      REAL,
    cvss_version    TEXT,
    cvss_vector     TEXT,
    cwe             TEXT,
    exploited       BOOLEAN NOT NULL DEFAULT FALSE,
    published_at    DATETIME,
    source          TEXT NOT NULL,
    reference_url   TEXT,
    nvd_checked_at  TEXT,
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified_at     DATETIME,
    updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_vuln_published
ON vulnerabilities(published_at DESC);

CREATE INDEX IF NOT EXISTS idx_vuln_severity
ON vulnerabilities(severity);

CREATE INDEX IF NOT EXISTS idx_vuln_exploited
ON vulnerabilities(exploited);

CREATE TABLE IF NOT EXISTS news (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    title           TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    url             TEXT NOT NULL UNIQUE,
    source          TEXT NOT NULL,
    published_at    DATETIME,
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_news_published
ON news(published_at DESC);

CREATE TABLE IF NOT EXISTS releases (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    project         TEXT NOT NULL,
    version         TEXT NOT NULL,
    title           TEXT NOT NULL DEFAULT '',
    description     TEXT NOT NULL DEFAULT '',
    url             TEXT NOT NULL UNIQUE,
    published_at    DATETIME,
    is_prerelease   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_releases_published
ON releases(published_at DESC);

CREATE TABLE IF NOT EXISTS sources (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    name            TEXT NOT NULL UNIQUE,
    status          TEXT NOT NULL DEFAULT 'unknown',
    last_checked    DATETIME,
    last_success    DATETIME,
    last_error      TEXT,
    items_collected INTEGER NOT NULL DEFAULT 0
);



CREATE TABLE IF NOT EXISTS kev_entries (
    cve_id              TEXT PRIMARY KEY,
    vendor_project      TEXT NOT NULL,
    product             TEXT NOT NULL,
    vulnerability_name  TEXT NOT NULL,
    date_added          DATE NOT NULL,
    required_action     TEXT NOT NULL,
    due_date            DATE NOT NULL,
    ransomware_use      TEXT NOT NULL DEFAULT 'Unknown',
    forensic_triage     TEXT,
    notes               TEXT NOT NULL DEFAULT '',
    cwes                TEXT NOT NULL DEFAULT '[]',
    updated_at          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY (cve_id)
        REFERENCES vulnerabilities(cve_id)
        ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_kev_date_added
ON kev_entries(date_added DESC);
