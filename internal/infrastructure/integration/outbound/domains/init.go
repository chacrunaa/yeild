package outbounddomains

import (
	"time"

	exampledomains "template-service/internal/infrastructure/integration/outbound/domains/example"
	notificationdomains "template-service/internal/infrastructure/integration/outbound/domains/notification"
	runtimedomains "template-service/internal/infrastructure/integration/outbound/domains/runtime"
)

// Container aggregates the outbound containers of domain integrations.
//
// This is the central hub of cross-domain communication: a domain publishes itself via
// <domain>.BindDomain(...), and a calling domain accesses it only through the
// outbound client. There are no direct imports between domains.
type Container struct {
	runtime      *runtimedomains.Container
	example      *exampledomains.Container
	notification *notificationdomains.Container
}

// InitContainer initializes the container of domain outbound integrations.
func InitContainer(timeout time.Duration) *Container {
	return &Container{
		runtime:      runtimedomains.InitContainer(timeout),
		example:      exampledomains.InitContainer(timeout),
		notification: notificationdomains.InitContainer(),
	}
}

// Runtime returns the outbound client container of the runtime domain.
func (c *Container) Runtime() *runtimedomains.Container {
	return c.runtime
}

// Example returns the outbound client container of the reference domain example.
func (c *Container) Example() *exampledomains.Container {
	return c.example
}

// Notification returns the outbound client (port) container of the notification domain.
func (c *Container) Notification() *notificationdomains.Container {
	return c.notification
}
