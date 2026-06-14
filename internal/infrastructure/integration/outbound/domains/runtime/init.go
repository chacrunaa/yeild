package runtimedomains

import "time"

// Container aggregates the outbound client of the runtime domain.
// Client is embedded as an interface — the contract methods are promoted to Container
type Container struct {
	Client
	timeout time.Duration
}

// InitContainer initializes the outbound client container of the runtime domain.
func InitContainer(timeout time.Duration) *Container {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	return &Container{timeout: timeout}
}

// BindDomain binds the container to the runtime domain's service container.
func (c *Container) BindDomain(domain DomainContainer) {
	c.Client = NewRuntimeClient(domain, c.timeout)
}
