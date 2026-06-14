package domains

import (
	exenums "template-service/internal/constants/business/example/enums/codes"
	exampleHandlers "template-service/internal/infrastructure/integration/inbound/http/handlers/api/v1/example"
	middlewareapp "template-service/internal/infrastructure/integration/inbound/http/middleware"
	"template-service/internal/utils"

	"github.com/go-chi/chi/v5"
)

// RegisterExampleRoutes registers the routes of the reference example domain under `/example`.
//
// Reference pattern for route registration: list (validated query), create (validated
// JSON) and read by path parameter (parsed UUID + authenticated path). All
// wrappers are infrastructural (middleware); the handler itself receives already
// validated data.
func RegisterExampleRoutes(r chi.Router, handler *exampleHandlers.ExampleHandlers, middleware *middlewareapp.Container) {
	middleware.Logger().AppInfo("Route: Registering example domain routes")

	r.Route("/example", func(r chi.Router) {
		r.Route("/items", func(r chi.Router) {
			r.Get("/", middlewareapp.WithValidatedQuery(
				middleware.Decoder(),
				middleware.Validator().Raw(),
				handler.Item().ListItems,
				middleware.Logger(),
			))
			r.Post("/", middlewareapp.WithValidatedJSON(
				middleware.Validator().Raw(),
				handler.Item().CreateItem,
				middleware.Logger(),
			))
			r.With(middlewareapp.WithPathValue("itemId", utils.ParseUUID, exenums.ItemInvalidUUID, middleware.Logger())).
				Get("/{itemId}", middlewareapp.WithAuthenticatedPath(
					"itemId",
					handler.Item().GetItem,
					middleware.Logger(),
				))
		})
	})
}
