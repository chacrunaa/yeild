package item

import (
	"context"

	statusenum "template-service/internal/constants/business/example/enums/domain"
	exmsg "template-service/internal/constants/business/example/message"
	runtimeenums "template-service/internal/constants/business/runtime/enums/domain"
	com "template-service/internal/constants/technical"
	runtimedto "template-service/internal/infrastructure/integration/outbound/domains/runtime/dto"
	examplemapper "template-service/internal/mappers/example"

	"github.com/google/uuid"
)

// createInTx is the multi-step orchestration of entity creation within a single transaction.
//
// Reference process.go: a business operation that touches ≥2 domain actions
// is performed atomically via WithTx. Here these are:
//  1. writing the entity to the DB (own domain);
//  2. enqueuing a notification in runtime.outbox (cross-domain, async — delivered by
//     the dispatch job through the notification port).
//
// Both steps are committed together: if either fails, everything is rolled back.
func (s *service) createInTx(ctx context.Context, id, actorID uuid.UUID, name string, status statusenum.ItemStatus) error {
	_ = actorID

	payload, err := examplemapper.ToItemCreatedPayload(id, name, status.String())
	if err != nil {
		s.log.AppError(exmsg.ItemCreateFailedLog, err, com.ItemID, id)
		return err
	}

	return s.txManager.WithTx(ctx, func(txCtx context.Context) error {
		if err := s.repo.Insert(txCtx, examplemapper.ToNewItem(id, name, status.String())); err != nil {
			s.log.AppError(exmsg.ItemCreateFailedLog, err, com.ItemID, id)
			return err
		}

		if _, err := s.runtime.PublishOutboxEvent(txCtx, &runtimedto.PublishOutboxEventRequest{
			EventType: string(runtimeenums.OutboxEventExampleItemCreated),
			Payload:   payload,
		}); err != nil {
			s.log.AppError(exmsg.ItemOutboxEnqueueFailed, err, com.ItemID, id)
			return err
		}

		return nil
	})
}
