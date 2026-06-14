package internal

import (
	"context"
	"template-service/internal/bootstrap"
	"template-service/internal/infrastructure/database/migrations"
	"template-service/internal/infrastructure/integration/inbound/http"
)

func RunApp() {
	cfg := bootstrap.MustLoadConfig()

	if cfg.Migration.Enabled {
		migrations.MustRunMigrations(cfg)
	}

	ctx := context.Background()
	container, shutdown := InitApp(ctx, cfg)

	http.StartServer(cfg, container.Transport().Inbound().HTTP(), container.Logg())
	shutdown(ctx)
}
