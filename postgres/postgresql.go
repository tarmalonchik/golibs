package postgres

import (
	"database/sql"
	"fmt"
	"sync"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/lib/pq"
)

type Postgres struct {
	db *sql.DB
}

var registerOnce sync.Once

func New(cfg Config) (*Postgres, error) {
	if cfg.GetPGDSN() == "" {
		return nil, nil
	}

	registerOnce.Do(func() {
		sql.Register("instrumented-postgres", pq.Driver{})
	})

	driver := "instrumented-postgres"
	if cfg.PgDriver == DriverPgx {
		driver = "pgx"
	}

	dbSQL, err := sql.Open(driver, cfg.GetPGDSN())
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	dbSQL.SetMaxIdleConns(cfg.GetPGMaxIdleConns())
	dbSQL.SetMaxOpenConns(cfg.GetPGMaxOpenConns())
	dbSQL.SetConnMaxLifetime(cfg.GetPGTimeout())

	return &Postgres{db: dbSQL}, nil
}

func (p *Postgres) GetDB() *sql.DB {
	return p.db
}
