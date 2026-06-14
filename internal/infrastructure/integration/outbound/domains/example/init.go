package exampledomains

import "time"

// Container aggregates the outbound client of the example domain.
// Client is embedded as an interface — the contract methods are promoted to Container.
type Container struct {
	Client
	timeout time.Duration
}

// InitContainer initializes the outbound client container of the example domain.
func InitContainer(timeout time.Duration) *Container {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Container{timeout: timeout}
}

// BindDomain binds the container to the example domain's service container.
func (c *Container) BindDomain(domain DomainContainer) {
	c.Client = NewExampleClient(domain, c.timeout)
}
