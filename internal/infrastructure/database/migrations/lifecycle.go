package migrations

import (
	"template-service/internal/bootstrap"
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/database/postgres"
	"database/sql"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/pressly/goose/v3"
)

// MustRunMigrations runs all available database migrations at system startup.
// Recursively traverses all subdirectories and applies the migrations.
// Aborts the application on error.
func MustRunMigrations(cfg config.Config) {
	InitGoose()
	db := postgres.MustOpenSQLDB(cfg.Database)
	defer db.Close()

	mustRunAllDirs(db, cfg.Migration.Dir)
}

// mustRunAllDirs applies migrations from all subdirectories.
func mustRunAllDirs(db *sql.DB, baseDir string) {
	dirs, err := collectMigrationDirs(baseDir)
	if err != nil {
		log.Fatalf("ERROR: failed to collect migration directories: %v", err)
	}

	// Sort directories by their lowest migration version to ensure
	// the correct execution order regardless of the directory name.
	sort.Slice(dirs, func(i, j int) bool {
		return minMigrationVersion(dirs[i]) < minMigrationVersion(dirs[j])
	})

	for _, dir := range dirs {
		goose.SetTableName("goose_" + filepath.Base(dir))
		if err := goose.Up(db, dir); err != nil {
			log.Fatalf("ERROR: migration failed in directory %s: %v", dir, err)
		}
	}
}

// minMigrationVersion returns the lowest numeric version prefix among all migration files in the directory.
// If there are no files or the version cannot be extracted, returns math.MaxInt64.
func minMigrationVersion(dir string) int64 {
	files, err := os.ReadDir(dir)
	if err != nil {
		return math.MaxInt64
	}

	min := int64(math.MaxInt64)
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		name := f.Name()
		if filepath.Ext(name) != ".sql" && filepath.Ext(name) != ".go" {
			continue
		}
		// Migration file: {version}_{name}.sql, the version is the first segment before '_'
		parts := strings.SplitN(name, "_", 2)
		if len(parts) < 1 {
			continue
		}
		v, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			continue
		}
		if v < min {
			min = v
		}
	}
	return min
}

// collectMigrationDirs recursively collects all directories that contain migration files.
func collectMigrationDirs(baseDir string) ([]string, error) {
	var dirs []string
	err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return nil
		}

		hasMigrations, err := dirHasMigrationFiles(path)
		if err != nil {
			return fmt.Errorf("checking for migration files in '%s': %w", path, err)
		}

		if hasMigrations {
			dirs = append(dirs, path)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("walking migrations directory '%s': %w", baseDir, err)
	}

	return dirs, nil
}

// dirHasMigrationFiles checks whether the directory contains .sql or .go migration files.
func dirHasMigrationFiles(dir string) (bool, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return false, fmt.Errorf("reading directory '%s': %w", dir, err)
	}

	for _, file := range files {
		if !file.IsDir() {
			name := file.Name()
			if filepath.Ext(name) == ".sql" || filepath.Ext(name) == ".go" {
				return true, nil
			}
		}
	}

	return false, nil
}

// WithMigrationDB opens a DB connection for migrations,
// passes it to the callback and guarantees a proper close.
func withMigrationDB(cfg config.Config, fn func(db *sql.DB)) {
	InitGoose()
	db := postgres.MustOpenSQLDB(cfg.Database)
	defer db.Close()

	fn(db)
}

// MustMigrateUp applies all available database migrations.
// Used to update the schema to the latest version.
// Aborts the application on error.
func MustMigrateUp() {
	cfg := bootstrap.MustLoadConfig()
	withMigrationDB(cfg, func(db *sql.DB) {
		mustRunAllDirs(db, cfg.Migration.Dir)
	})
}

// MustMigrateDown rolls back the last applied migration.
// Used for incremental rollback of schema changes.
// Aborts the application on error.
func MustMigrateDown() {
	cfg := bootstrap.MustLoadConfig()
	withMigrationDB(cfg, func(db *sql.DB) {
		if err := goose.Down(db, cfg.Migration.Dir); err != nil {
			log.Fatal("migration down failed:", err)
		}
	})
}

// MustMigrateDownTo rolls back migrations to the specified schema version.
// Useful for returning the DB to a particular state.
// Aborts the application on error.
func MustMigrateDownTo(version string) {
	v, err := strconv.ParseInt(version, 10, 64)
	if err != nil {
		log.Fatal("invalid migration version:", err)
	}
	cfg := bootstrap.MustLoadConfig()
	withMigrationDB(cfg, func(db *sql.DB) {
		if err := goose.DownTo(db, cfg.Migration.Dir, v); err != nil {
			log.Fatal("migration down-to failed:", err)
		}
	})
}

// MustMigrateStatus prints the current status of database migrations.
// Shows applied and pending migrations across all directories.
// Aborts the application on error.
func MustMigrateStatus() {
	cfg := bootstrap.MustLoadConfig()
	withMigrationDB(cfg, func(db *sql.DB) {
		dirs, err := collectMigrationDirs(cfg.Migration.Dir)
		if err != nil {
			log.Fatalf("ERROR: failed to collect migration directories for status: %v", err)
		}
		for _, dir := range dirs {
			goose.SetTableName("goose_" + filepath.Base(dir))
			if err := goose.Status(db, dir); err != nil {
				log.Fatalf("migration status failed (%s): %v", dir, err)
			}
		}
	})
}

// MustMigrateVersion prints the current database schema version.
// Used for diagnosing the state of migrations.
// Aborts the application on error.
func MustMigrateVersion() {
	cfg := bootstrap.MustLoadConfig()
	withMigrationDB(cfg, func(db *sql.DB) {
		if err := goose.Version(db, cfg.Migration.Dir); err != nil {
			log.Fatal("migration version failed:", err)
		}
	})
}

// MustMigrateCreate creates a new migration file of the specified type.
// Supports SQL and Go migrations.
// Aborts the application on error.
func MustMigrateCreate(name, typ string) {
	cfg := bootstrap.MustLoadConfig()
	withMigrationDB(cfg, func(db *sql.DB) {
		if err := goose.Create(db, cfg.Migration.Dir, name, typ); err != nil {
			log.Fatal("migration create failed:", err)
		}
	})
}
