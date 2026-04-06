package config

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	Host     string `yaml:"host" env:"DB_HOST" env-default:"localhost"`
	Port     int    `yaml:"port" env:"DB_PORT" env-default:"5432"`
	User     string `yaml:"user" env:"DB_USER" env-default:"indexer"`
	Password string `yaml:"password" env:"DB_PASSWORD" env-default:"indexerpass"`
	Name     string `yaml:"name" env:"DB_NAME" env-default:"indexer_db"`
	SSLMode  string `yaml:"sslmode" env:"DB_SSLMODE" env-default:"disable"`
	MaxConns int    `yaml:"max_conns" env:"DB_MAX_CONNS" env-default:"10"`
	MinConns int    `yaml:"min_conns" env:"DB_MIN_CONNS" env-default:"2"`
}

// ConnectionString returns a PostgreSQL connection string
func (c *DatabaseConfig) ConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode,
	)
}

// DSN returns a PostgreSQL Data Source Name for pgx
func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode,
	)
}

// Database represents a database connection pool
type Database struct {
	Pool *pgxpool.Pool
	cfg  *DatabaseConfig
}

// NewDatabase creates a new database connection pool
func NewDatabase(cfg *DatabaseConfig) (*Database, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Create connection pool configuration
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Configure connection pool
	poolConfig.MaxConns = int32(cfg.MaxConns)
	poolConfig.MinConns = int32(cfg.MinConns)
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute
	poolConfig.HealthCheckPeriod = time.Minute

	// Create connection pool
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Database{
		Pool: pool,
		cfg:  cfg,
	}, nil
}

// Close closes the database connection pool
func (db *Database) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}

// Migrate runs database migrations
func (db *Database) Migrate(migrationsDir string) error {
	// Read migration files
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Sort files by name (they should be prefixed with numbers)
	// For simplicity, we'll execute them in alphabetical order
	// In a real implementation, you might want to use a migration library
	// like golang-migrate or implement version tracking

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		// Check if it's a SQL file
		name := file.Name()
		if len(name) < 4 || name[len(name)-4:] != ".sql" {
			continue
		}

		// Read migration file
		path := fmt.Sprintf("%s/%s", migrationsDir, name)
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", name, err)
		}

		// Execute migration
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		_, err = db.Pool.Exec(ctx, string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", name, err)
		}

		fmt.Printf("Applied migration: %s\n", name)
	}

	return nil
}

// HealthCheck checks if the database is healthy
func (db *Database) HealthCheck(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

// Stats returns database connection pool statistics
func (db *Database) Stats() map[string]interface{} {
	stats := db.Pool.Stat()
	return map[string]interface{}{
		"total_connections":        stats.TotalConns(),
		"idle_connections":         stats.IdleConns(),
		"max_connections":          stats.MaxConns(),
		"acquired_connections":     stats.AcquiredConns(),
		"canceled_acquires":        stats.CanceledAcquireCount(),
		"constructing_connections": stats.ConstructingConns(),
		"new_connections_count":    stats.NewConnsCount(),
		"max_lifetime_duration":    stats.MaxConnLifetime().String(),
		"max_idle_duration":        stats.MaxConnIdleTime().String(),
	}
}
