package postgres

import (
	"fmt"
	"time"
)

type Config struct {
	PgProto          string        `env:"POSTGRES_PROTO" envDefault:"tcp"`
	PgURL            string        `env:"POSTGRES_URL" envDefault:""`
	PgAddress        string        `env:"POSTGRES_ADDRESS" envDefault:"localhost"`
	PgPort           string        `env:"POSTGRES_PORT" envDefault:""`
	PgDB             string        `env:"POSTGRES_DB" envDefault:""`
	PgUser           string        `env:"POSTGRES_USER" envDefault:""`
	PgPassword       string        `env:"POSTGRES_PASS" envDefault:""`
	PgSSLMode        string        `env:"POSTGRES_SSL_MODE" envDefault:"verify-full"`
	PgMigrationsPath string        `env:"POSTGRES_MIGRATIONSPATH" envDefault:"file:migrations"`
	PgTimeout        time.Duration `env:"POSTGRES_TIMEOUT" envDefault:"5s"`
	// seconds; without it a dead address from DNS round robin holds the connection for the kernel TCP timeout (~2 min)
	PgConnectTimeout int `env:"POSTGRES_CONNECT_TIMEOUT" envDefault:"5"`
	PGMaxIdleConns   int `env:"POSTGRES_MAX_IDLE_CONNS" envDefault:"10"`
	PGMaxOpenConns   int `env:"POSTGRES_MAX_OPEN_CONNS" envDefault:"15"`
	// DriverPq (lib/pq) or DriverPgx (pgx stdlib). Through pgbouncer in transaction mode lib/pq can send Bind
	// to another server connection than its Parse; pgx works there when pgbouncer has max_prepared_statements.
	PgDriver string `env:"POSTGRES_DRIVER" envDefault:"pq"`
}

const (
	DriverPq  = "pq"
	DriverPgx = "pgx"
)

func (c *Config) GetPGMigrationsPath() string { return c.PgMigrationsPath }
func (c *Config) GetPGMaxIdleConns() int      { return c.PGMaxIdleConns }
func (c *Config) GetPGMaxOpenConns() int      { return c.PGMaxOpenConns }
func (c *Config) GetPGTimeout() time.Duration { return c.PgTimeout }

func (c *Config) GetPGAddress() string {
	return c.PgAddress + ":" + c.PgPort
}

func (c *Config) GetPGDSN() string {
	pgURL := c.PgURL
	if pgURL == "" {
		pgURL = fmt.Sprintf(
			"postgres://%s:%s@%s/%s?sslmode=%s",
			c.PgUser,
			c.PgPassword,
			c.GetPGAddress(),
			c.PgDB,
			c.PgSSLMode,
		)
		if c.PgConnectTimeout > 0 {
			pgURL += fmt.Sprintf("&connect_timeout=%d", c.PgConnectTimeout)
		}
	}
	return pgURL
}
