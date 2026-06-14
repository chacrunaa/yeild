package adapter

import (
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/logger"
	"database/sql"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// GormDB wraps *gorm.DB
// Used as a dependency in GORM-based repositories.
type GormDB struct {
	db *gorm.DB
}

// DB returns the *gorm.DB database instance.
func (g *GormDB) DB() *gorm.DB {
	return g.db
}

// MustInit initializes a GORM *gorm.DB from an existing *sql.DB connection.
// Panics if GORM initialization fails.
func MustInit(sqlDB *sql.DB, logg *logger.Logger, env string) *GormDB {
	if logg != nil {
		logg.AppInfo("Initializing GORM on top of an existing *sql.DB")
	}

	logLevel := gormlogger.Silent
	if env == "development" {
		logLevel = gormlogger.Warn
	}

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{
		Logger:                 gormlogger.Default.LogMode(logLevel),
		SkipDefaultTransaction: true,
		PrepareStmt:            false,
	})
	if err != nil {
		panic(fmt.Sprintf("gorm: initialization error: %v", err))
	}

	if logg != nil {
		logg.AppInfo("GORM initialized successfully")
	}

	return &GormDB{db: db}
}

// NewSQLDB creates a *sql.DB connection using the pgx stdlib adapter.
// Used as a shared connection bridge between pgx and GORM.
func NewSQLDB(cfg config.DatabaseConfig) *sql.DB {
	connString := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode,
	)

	db, err := sql.Open("pgx", connString)
	if err != nil {
		panic(fmt.Sprintf("gorm: failed to open sql.DB: %v", err))
	}

	return db
}
