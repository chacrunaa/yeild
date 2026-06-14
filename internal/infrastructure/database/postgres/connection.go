package postgres

import (
	"context"
	config "template-service/internal/bootstrap/data"
	msg "template-service/internal/constants/technical/system/message"
	"template-service/internal/infrastructure/logger"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

// DB encapsulates the PostgreSQL connection pool.
// Used as the database access point within the application.
type DB struct {
	pool *pgxpool.Pool
}

// New creates a PostgreSQL connection pool and verifies the connection.
// Returns an error if the database cannot be reached.
func New(ctx context.Context, logg *logger.Logger, cfg config.DatabaseConfig) (*DB, error) {
	logg.AppInfo("Creating PostgreSQL connection pool")

	connString := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode,
	)

	poolCfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		logg.AppError(msg.DatabaseParseConfigFailedLog, err)
		return nil, fmt.Errorf(msg.DatabaseParseConfigFailedFmt, err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		logg.AppError("Failed to create PostgreSQL connection pool", err)
		return nil, fmt.Errorf("database: create pool: %w", err)
	}

	logg.AppInfo("Checking database connection (ping)")
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		logg.AppError("Database ping failed", err)
		return nil, fmt.Errorf("database: ping failed: %w", err)
	}

	logg.AppInfo("PostgreSQL connection pool created successfully")
	return &DB{pool: pool}, nil
}

// Pool returns the PostgreSQL connection pool.
// Use only at the repository layer.
func (db *DB) Pool() *pgxpool.Pool {
	return db.pool
}

// Close closes the PostgreSQL connection pool.
// Safe to call more than once.
func (db *DB) Close() {
	if db.pool != nil {
		log.Println("Closing PostgreSQL connection pool")
		db.pool.Close()
	}
}

// MustInit initializes the database connection.
// Aborts the application on error.
func MustInit(ctx context.Context, logg *logger.Logger, cfg config.DatabaseConfig) *DB {
	logg.AppInfo("Initializing database connection")

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	db, err := New(dbCtx, logg, config.DatabaseConfig{
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Password: cfg.Password,
		Name:     cfg.Name,
		SSLMode:  cfg.SSLMode,
	})
	if err != nil {
		panic(err)
	}

	logg.AppInfo("Database connection established successfully")
	return db
}

// MustOpenSQLDB opens a PostgreSQL connection
// via database/sql for auxiliary operations
// (migrations, CLI, maintenance tasks).
// Aborts the application on error.
func MustOpenSQLDB(cfg config.DatabaseConfig) *sql.DB {
	log.Println("Opening SQL database connection")

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name, cfg.SSLMode,
	)

	log.Printf(
		"Connecting to PostgreSQL: host=%s port=%d dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.Name, cfg.SSLMode,
	)

	database, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatal("Failed to open SQL database connection:", err)
	}

	log.Println("SQL database connection created successfully")
	return database
}

const uniqueViolationCode = "23505"

// IsUniqueViolation reports whether the error corresponds to a PostgreSQL unique constraint violation.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode
}
