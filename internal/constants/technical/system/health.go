package system

import "time"

// Statuses for health responses (the status and deps fields in JSON).
const (
	HealthStatusOK   = "ok"
	HealthStatusDown = "down"
)

// HealthDepPostgres — the Postgres dependency key in the readiness report.
const HealthDepPostgres = "postgres"

// HealthReadyTimeout — the maximum time for a dependency readiness check.
const HealthReadyTimeout = 2 * time.Second
