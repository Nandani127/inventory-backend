package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// IMPORTANT: This pattern is RELATIVE to this file's folder (internal/db/migrate).
// So it expects your SQL at: internal/db/migrate/migrations/*.sql
//
//go:embed migrations/*.sql
var embeddedMigrations embed.FS

const (
	embeddedDir = "migrations" // path inside the embedded FS
	dialect     = "postgres"

	// Retry settings for migration operations
	mig_maxRetries   = 3
	mig_retryDelay   = 2 * time.Second
	connTimeout      = 15 * time.Second
	migrationTimeout = 60 * time.Second
)

// Up applies all pending migrations using embedded SQL files.
// Automatically retries on transient failures (connection issues, locks, etc.)
func Up(ctx context.Context, dsn string) error {
	var lastErr error

	// Retry logic for transient failures
	for attempt := 1; attempt <= mig_maxRetries; attempt++ {
		err := runMigrations(ctx, dsn)
		if err == nil {
			return nil // success
		}

		lastErr = err

		// Check if error is retryable
		if !isRetryableError(err) {
			return fmt.Errorf("migration failed (non-retryable): %w", err)
		}

		if attempt < mig_maxRetries {
			log.Printf("[Migrate] Attempt %d/%d failed: %v (retrying in %v)",
				attempt, mig_maxRetries, err, mig_retryDelay)
			time.Sleep(mig_retryDelay)
		}
	}

	return fmt.Errorf("migration failed after %d attempts: %w", mig_maxRetries, lastErr)
}

// runMigrations executes the actual migration logic
func runMigrations(ctx context.Context, dsn string) error {
	// Open database connection
	db, err := openDatabase(ctx, dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Configure goose
	goose.SetBaseFS(embeddedMigrations)
	goose.SetDialect(dialect)
	goose.SetVerbose(false) // set to true for debugging

	// Apply migrations with timeout
	migrationCtx, cancel := context.WithTimeout(ctx, migrationTimeout)
	defer cancel()

	// Run migrations in a goroutine to respect context timeout
	errChan := make(chan error, 1)
	go func() {
		errChan <- goose.UpContext(migrationCtx, db, embeddedDir)
	}()

	select {
	case err := <-errChan:
		if err != nil {
			return fmt.Errorf("goose migration failed: %w", err)
		}
		log.Println("[Migrate] All migrations applied successfully")
		return nil
	case <-migrationCtx.Done():
		return fmt.Errorf("migration timeout exceeded (%v)", migrationTimeout)
	}
}

// openDatabase opens and configures a database connection for migrations
func openDatabase(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	// Configure connection pool for migrations
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	// Verify connectivity
	pingCtx, cancel := context.WithTimeout(ctx, connTimeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return db, nil
}

// isRetryableError determines if a migration error is worth retrying
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	errMsg := strings.ToLower(err.Error())

	// Retryable errors
	retryablePatterns := []string{
		"connection refused",
		"connection reset",
		"timeout",
		"deadlock",
		"could not obtain lock",
		"too many connections",
		"server closed the connection",
	}

	for _, pattern := range retryablePatterns {
		if strings.Contains(errMsg, pattern) {
			return true
		}
	}

	return false
}

// Down rolls back the last migration (use with caution)
func Down(ctx context.Context, dsn string) error {
	db, err := openDatabase(ctx, dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	goose.SetDialect(dialect)
	goose.SetBaseFS(embeddedMigrations)

	if err := goose.Down(db, embeddedDir); err != nil {
		return fmt.Errorf("goose down failed: %w", err)
	}

	log.Println("[Migrate] Last migration rolled back")
	return nil
}
