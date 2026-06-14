package database

import (
	"context"
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/database/postgres"
	"template-service/internal/infrastructure/database/postgres/transaction"
	"template-service/internal/infrastructure/logger"
)

// Container aggregates the database access components.
// Used for managing transactions
// and accessing PostgreSQL.
type Container struct {
	txManager       *transaction.TxManager
	querierProvider transaction.QuerierProvider
	db              *postgres.DB
	logger          *logger.Logger
}

// InitDatabaseContainer initializes the database container.
// Creates the PostgreSQL connection and the transaction infrastructure.
func InitDatabaseContainer(ctx context.Context, cfg config.DatabaseConfig, log *logger.Logger) *Container {
	log.AppInfo("Started initialization of the database container")

	db := postgres.MustInit(ctx, log, cfg)
	txManager := transaction.NewTxManager(db.Pool())
	querierProvider := transaction.NewDBQuerierProvider(db.Pool())

	container := &Container{
		db:              db,
		txManager:       txManager,
		querierProvider: querierProvider,
		logger:          log,
	}

	log.AppInfo("Database container initialized successfully")

	return container
}

func (d *Container) GetTxManager() *transaction.TxManager {
	return d.txManager
}

func (d *Container) GetQuerierProvider() transaction.QuerierProvider {
	return d.querierProvider
}

func (d *Container) GetDB() *postgres.DB {
	return d.db
}

func (d *Container) GetLogger() *logger.Logger {
	return d.logger
}
