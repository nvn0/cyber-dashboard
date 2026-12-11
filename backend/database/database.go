package database

import (
    "database/sql"
    "embed"
    "fmt"

    _ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema embed.FS

func Open(path string) (*sql.DB, error) {
    db, err := sql.Open("sqlite", path)
    if err != nil {
        return nil, fmt.Errorf("open database: %w", err)
    }

    db.SetMaxOpenConns(1)
    db.SetMaxIdleConns(1)

    if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
        db.Close()
        return nil, fmt.Errorf("enable WAL: %w", err)
    }

    if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
        db.Close()
        return nil, fmt.Errorf("set busy timeout: %w", err)
    }

    if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
        db.Close()
        return nil, fmt.Errorf("enable foreign keys: %w", err)
    }

    schemaSQL, err := schema.ReadFile("schema.sql")
    if err != nil {
        db.Close()
        return nil, fmt.Errorf("read schema: %w", err)
    }

    if _, err := db.Exec(string(schemaSQL)); err != nil {
        db.Close()
        return nil, fmt.Errorf("initialize schema: %w", err)
    }

    if err := db.Ping(); err != nil {
        db.Close()
        return nil, fmt.Errorf("ping database: %w", err)
    }

    return db, nil
}
