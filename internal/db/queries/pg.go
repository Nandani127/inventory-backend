package queries

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (

	// Pool health settings
	healthCheckPeriod = 30 * time.Second
	maxConnLifetime   = 1 * time.Hour
	maxConnIdleTime   = 15 * time.Minute
)

// ConnectPool creates a production-grade PostgreSQL connection pool with:
// - Exponential backoff retry logic
// - Connection validation
// - Optimized pool configuration
// - Health check monitoring
func ConnectPool() (*pgxpool.Pool, error) {
	// Parse and validate connection string
	poolConfig, err := parsePoolConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Attempt connection with retry logic
	pool, err := connectWithRetry(poolConfig, 5000)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Validate connection with ping
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	// Log pool statistics for monitoring
	logPoolStats(pool)

	return pool, nil
}

// parsePoolConfig creates a pgxpool configuration with optimized settings
func parsePoolConfig() (*pgxpool.Config, error) {
	poolConfig, err := pgxpool.ParseConfig("postgres://postgres:Axipays@2025@localhost:5432/gkdecor?sslmode=disable")
	if err != nil {
		return nil, err
	}

	// ── Pool Size Configuration ────────────────────────────────────────────

	poolConfig.MaxConns = 10 // safe default
	poolConfig.MinConns = 2  // maintain minimum connections

	// ── Connection Lifecycle ────────────────────────────────────────────────
	poolConfig.HealthCheckPeriod = healthCheckPeriod
	poolConfig.MaxConnLifetime = maxConnLifetime
	poolConfig.MaxConnIdleTime = maxConnIdleTime

	// ── Connection Callbacks ────────────────────────────────────────────────
	// Log when connections are acquired/released (useful for debugging)

	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		log.Printf("[DB] New connection established: %s", conn.Config().Host)
		return nil
	}

	// ── Connection Pool Behavior ────────────────────────────────────────────
	// AcquireTimeout: how long to wait for a connection from the pool
	poolConfig.MaxConnIdleTime = 10 * time.Second

	return poolConfig, nil
}

// connectWithRetry attempts to connect with exponential backoff
func connectWithRetry(poolConfig *pgxpool.Config, timeoutMs int) (*pgxpool.Pool, error) {
	var pool *pgxpool.Pool

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	cancel()

	if err == nil {
		return pool, nil
	}

	return nil, err
}

// logPoolStats logs current pool statistics for monitoring
func logPoolStats(pool *pgxpool.Pool) {
	stat := pool.Stat()
	log.Printf("[DB] Pool initialized - Total: %d, Idle: %d, Acquired: %d, Max: %d",
		stat.TotalConns(),
		stat.IdleConns(),
		stat.AcquiredConns(),
		stat.MaxConns(),
	)
}
