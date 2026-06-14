package notificationdomains

import (
	"context"

	notificationdto "template-service/internal/infrastructure/integration/outbound/domains/notification/dto"
)

// Container aggregates the outbound client of the notification domain.
//
// By default the contract is not implemented (impl == nil) and any Notify call
// returns ErrNotImplemented. When the developer implements the notification domain,
// they bind the real implementation via BindDomain — following the same pattern as
// the other domains (see service/init.go and outbound/domains/<domain>).
type Container struct {
	impl Client
}

// InitContainer initializes the outbound client container of the notification domain.
func InitContainer() *Container {
	return &Container{}
}

// BindDomain binds the container to the notification domain implementation.
func (c *Container) BindDomain(impl Client) {
	c.impl = impl
}

// Notify delegates the call to the implementation or returns ErrNotImplemented.
func (c *Container) Notify(ctx context.Context, req *notificationdto.NotifyRequest) error {
	if c.impl == nil {
		return ErrNotImplemented
	}
	return c.impl.Notify(ctx, req)
}
