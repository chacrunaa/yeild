package internal

import (
	"context"
	config "template-service/internal/bootstrap/data"
	"template-service/internal/constants/technical/system/message"
	"template-service/internal/infrastructure/database"
	gormadapter "template-service/internal/infrastructure/database/gorm/adapter"
	"template-service/internal/infrastructure/database/postgres"
	"template-service/internal/infrastructure/database/postgres/transaction"
	"template-service/internal/infrastructure/integration"
	"template-service/internal/infrastructure/integration/inbound"
	"template-service/internal/infrastructure/integration/outbound"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/repository"
	"template-service/internal/service"
	"database/sql"
)

// Container represents the application's root container.
type Container struct {
	services     *service.ServicesContainer
	repositories *repository.RepositoriesContainer
	integration  *integration.Container
	database     *database.Container
	gormDB       *gormadapter.GormDB
	logg         *logger.Logger
	config       *config.Config
}

// InitApp initializes all application components.
func InitApp(ctx context.Context, cfg config.Config) (*Container, func(context.Context) error) {
	logg := logger.MustInit(cfg.App.Env)
	db := postgres.MustInit(ctx, logg, cfg.Database)

	qp := transaction.NewDBQuerierProvider(db.Pool())
	txm := transaction.NewTxManager(db.Pool())

	sqlDB := gormadapter.NewSQLDB(cfg.Database)
	gormDB := gormadapter.MustInit(sqlDB, logg, cfg.App.Env)

	repositories := repository.InitRepositories(qp, gormDB, logg)
	outboundContainer := outbound.InitOutbound(ctx, cfg, logg)
	services := service.InitServices(&cfg, logg, repositories, txm, outboundContainer)
	inboundContainer := inbound.InitInbound(cfg, logg, services, db.Pool())
	integrationContainer := integration.InitIntegration(inboundContainer, outboundContainer, logg)
	databaseContainer := database.InitDatabaseContainer(ctx, cfg.Database, logg)

	container := &Container{
		config:       &cfg,
		database:     databaseContainer,
		repositories: repositories,
		services:     services,
		integration:  integrationContainer,
		gormDB:       gormDB,
		logg:         logg,
	}

	return container, makeAppShutdown(logg, db, sqlDB)
}

func (a *Container) Services() *service.ServicesContainer            { return a.services }
func (a *Container) Repositories() *repository.RepositoriesContainer { return a.repositories }
func (a *Container) Transport() *integration.Container               { return a.integration }
func (a *Container) Database() *database.Container                   { return a.database }
func (a *Container) Config() *config.Config                          { return a.config }
func (a *Container) Logg() *logger.Logger                            { return a.logg }

func makeAppShutdown(
	logg *logger.Logger,
	db *postgres.DB,
	sqlDB *sql.DB,
) func(context.Context) error {
	return func(ctx context.Context) error {
		logg.AppInfo(message.AppShutdownStartedLog)

		if sqlDB != nil {
			logg.AppInfo(message.AppGormDBCloseLog)
			if err := sqlDB.Close(); err != nil {
				logg.AppError(message.AppGormDBCloseFailedLog, err)
			}
		}

		if db != nil {
			logg.AppInfo(message.AppDatabaseCloseLog)
			db.Close()
		}

		logg.AppInfo(message.AppShutdownCompletedLog)
		return nil
	}
}
