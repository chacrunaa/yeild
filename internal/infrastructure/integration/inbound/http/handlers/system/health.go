package system

import (
	"context"
	"net/http"

	systemconst "template-service/internal/constants/technical/system"
	"template-service/internal/infrastructure/integration/inbound/http/response"
)

// Pinger checks the availability of a dependency (implemented by *pgxpool.Pool).
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler is responsible for the health-check endpoints.
type HealthHandler struct {
	db Pinger
}

// NewHealthHandler creates a HealthHandler with the dependency for the readiness check.
func NewHealthHandler(db Pinger) *HealthHandler {
	return &HealthHandler{db: db}
}

// livePayload is the body of the liveness response.
type livePayload struct {
	Status string `json:"status"`
}

// readyPayload is the body of the readiness response with per-dependency details.
type readyPayload struct {
	Status string            `json:"status"`
	Deps   map[string]string `json:"deps"`
}

// Live is the liveness probe: the process is alive, without checking dependencies.
func (h *HealthHandler) Live(w http.ResponseWriter, _ *http.Request) {
	response.WriteSuccessResponse(w, http.StatusOK, livePayload{Status: systemconst.HealthStatusOK})
}

// Check is an alias for Live for compatibility with the old /health.
func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	h.Live(w, r)
}

// Ready is the readiness probe: 200 when the DB is available, otherwise 503; details are in the body.
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	depStatus := systemconst.HealthStatusOK
	status := systemconst.HealthStatusOK
	code := http.StatusOK

	if h.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), systemconst.HealthReadyTimeout)
		defer cancel()
		if err := h.db.Ping(ctx); err != nil {
			depStatus = systemconst.HealthStatusDown
			status = systemconst.HealthStatusDown
			code = http.StatusServiceUnavailable
		}
	}

	response.WriteSuccessResponse(w, code, readyPayload{
		Status: status,
		Deps:   map[string]string{systemconst.HealthDepPostgres: depStatus},
	})
}
