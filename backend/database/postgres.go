package database

import (
	"database/sql"
	"fmt"

	"ai-classroom/backend/config"

	"github.com/XSAM/otelsql"
	_ "github.com/lib/pq"
)

func ConnectDB(cfg *config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	db, err := otelsql.Open(
		"postgres",
		dsn,
		otelsql.WithSpanOptions(otelsql.SpanOptions{
			Ping:           true,
			DisableQuery:   true,
			DisableErrSkip: true,
			RecordError: func(err error) bool {
				return false
			},
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)

	return db, nil
}
