package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // <--- CHANGED: New Import
)

type DB struct {
	Conn *sql.DB
}

func NewDatabase() (*DB, error) {
	// 1. Determine Path
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home dir: %w", err)
	}
	
	appDataDir := filepath.Join(homeDir, ".froztella")
	if err := os.MkdirAll(appDataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data dir: %w", err)
	}

	dbPath := filepath.Join(appDataDir, "froztella.db")
	log.Println("Database Path:", dbPath)

	// 2. Connect
	// CHANGED: Driver name is now "sqlite", not "sqlite3"
	conn, err := sql.Open("sqlite", dbPath) 
	if err != nil {
		return nil, err
	}

	// 3. Pragma Settings (Keep these, they still work!)
	if _, err := conn.Exec("PRAGMA journal_mode = WAL;"); err != nil {
		return nil, fmt.Errorf("failed to set WAL mode: %w", err)
	}
	if _, err := conn.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}
    if _, err := conn.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		return nil, fmt.Errorf("failed to set busy timeout: %w", err)
	}

	return &DB{Conn: conn}, nil
}

// Close gracefully shuts down the DB
func (d *DB) Close() {
	if d.Conn != nil {
		d.Conn.Close()
	}
}