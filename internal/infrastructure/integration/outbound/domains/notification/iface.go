package notificationdomains

import (
	"context"
	"errors"

	notificationdto "template-service/internal/infrastructure/integration/outbound/domains/notification/dto"
)

// ErrNotImplemented is returned while the notification domain is not implemented and not
// bound via BindDomain. This is an explicit marker of an unclosed contract for the
// developer implementing the notifications domain.
var ErrNotImplemented = errors.New("notification domain is not implemented: implement the notification domain and bind it via Notification().BindDomain")

// Client is the notification domain port for outbound calls from other domains and
// the dispatch-job. There is no implementation in the template: the developer implements
// and binds the notification domain contract.
type Client interface {
	// Notify delivers a notification based on the generic request.
	Notify(ctx context.Context, req *notificationdto.NotifyRequest) error
}
