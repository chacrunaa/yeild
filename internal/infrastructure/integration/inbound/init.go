package inbound

import (
	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/decoder"
	"template-service/internal/infrastructure/integration/inbound/http"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/infrastructure/validate"
	"template-service/internal/service"

	"github.com/go-playground/form"
	"github.com/jackc/pgx/v5/pgxpool"
)

// InboundContainer aggregates the application's inbound transports.
type InboundContainer struct {
	http *http.Container
}

// InitInbound initializes the inbound integrations container.
func InitInbound(
	cfg config.Config,
	logg *logger.Logger,
	services *service.ServicesContainer,
	db *pgxpool.Pool,
) InboundContainer {
	logg.Info("Started initialization of the inbound container")

	dec := decoder.NewFormDecoder(form.NewDecoder(), logg)
	validator := validate.New(cfg.Validate, logg)

	container := InboundContainer{
		http: http.InitHttpContainer(logg, dec, validator, services, db),
	}

	logg.Info("Inbound container initialized successfully")

	return container
}

func (i InboundContainer) HTTP() *http.Container {
	return i.http
}
