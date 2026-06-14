package domains

import (
	runtimeenums "template-service/internal/constants/business/runtime/enums/codes"
	systemenums "template-service/internal/constants/technical/system/enums/codes"
	runtimeHandlers "template-service/internal/infrastructure/integration/inbound/http/handlers/api/v1/runtime"
	middlewareapp "template-service/internal/infrastructure/integration/inbound/http/middleware"
	"template-service/internal/utils"

	"github.com/go-chi/chi/v5"
)

// RegisterRuntimeRoutes registers the routes of the runtime domain under `/runtime`.
func RegisterRuntimeRoutes(r chi.Router, handler *runtimeHandlers.RuntimeHandlers, middleware *middlewareapp.Container) {
	middleware.Logger().AppInfo("Route: Registering runtime domain routes")

	r.Route("/runtime", func(r chi.Router) {
		r.Route("/jobs", func(r chi.Router) {
			r.Get("/", middlewareapp.WithValidatedQuery(
				middleware.Decoder(),
				middleware.Validator().Raw(),
				handler.Job().ListJobs,
				middleware.Logger(),
			))
			r.With(middlewareapp.WithPathValue("jobId", utils.ParseUUID, runtimeenums.JobInvalidUUID, middleware.Logger())).
				Get("/{jobId}", middlewareapp.WithAuthenticatedPath(
					"jobId",
					handler.Job().GetJob,
					middleware.Logger(),
				))
			r.With(middlewareapp.WithPathValue("jobType", utils.ParseRequiredTrimmedString, systemenums.ValidationFailed, middleware.Logger())).
				Post("/{jobType}/rerun", middlewareapp.WithAuthenticatedPathJSON(
					"jobType",
					middleware.Validator().Raw(),
					handler.Job().RerunJob,
					middleware.Logger(),
				))
		})
	})
}
