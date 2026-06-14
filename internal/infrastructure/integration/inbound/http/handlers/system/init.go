package system

// SystemHandlers aggregates the system HTTP handlers (health).
type SystemHandlers struct {
	health *HealthHandler
}

// InitSystemHandlers initializes the system handlers.
func InitSystemHandlers(db Pinger) *SystemHandlers {
	return &SystemHandlers{
		health: NewHealthHandler(db),
	}
}

func (h *SystemHandlers) Health() *HealthHandler {
	return h.health
}
