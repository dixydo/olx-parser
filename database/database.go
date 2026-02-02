package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

func Connect(cfg Config) (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("database connection error: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("connection check error: %w", err)
	}

	log.Println("Successful database connection")
	return db, nil
}

func InitSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS filters (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		url TEXT NOT NULL,
		keywords TEXT[],
		location VARCHAR(255),
		max_pages INTEGER DEFAULT 5,
		refresh_time INTEGER DEFAULT 30,
		refreshed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ads (
		id SERIAL PRIMARY KEY,
		filter_id INTEGER NOT NULL REFERENCES filters(id) ON DELETE CASCADE,
		external_id VARCHAR(255) NOT NULL,
		title TEXT NOT NULL,
		price INTEGER NOT NULL,
		location VARCHAR(255),
		url TEXT NOT NULL,
		parsed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(external_id, filter_id)
	);

	CREATE INDEX IF NOT EXISTS idx_ads_filter_id ON ads(filter_id);
	CREATE INDEX IF NOT EXISTS idx_ads_external_id ON ads(external_id);
	CREATE INDEX IF NOT EXISTS idx_filters_name ON filters(name);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("database schema creation error: %w", err)
	}

	// Ensure columns exist for older installations
	alterStmts := []string{
		`ALTER TABLE filters ADD COLUMN IF NOT EXISTS refresh_time INTEGER DEFAULT 30`,
		`ALTER TABLE filters ADD COLUMN IF NOT EXISTS refreshed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP`,
	}
	for _, stmt := range alterStmts {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("database alter schema error: %w", err)
		}
	}

	log.Println("Database schema successfully initialized")
	return nil
}
