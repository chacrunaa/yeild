package outbox

import (
	"context"
	msg "template-service/internal/constants/business/runtime/message"
	com "template-service/internal/constants/technical"
	"time"

	runtimedto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime"
	"template-service/internal/infrastructure/logger"
	runtimemapper "template-service/internal/mappers/runtime"
	outboxRepo "template-service/internal/repository/runtime/outbox"

	"github.com/google/uuid"
)

type service struct {
	repo outboxRepo.Repository
	log  *logger.Logger
}

// NewService creates a service for working with runtime.outbox.
func NewService(repo outboxRepo.Repository, log *logger.Logger) Service {
	return &service{repo: repo, log: log}
}

func (s *service) Insert(ctx context.Context, req *runtimedto.InsertRequest) (uuid.UUID, error) {
	if req == nil {
		return uuid.Nil, nil
	}

	id := uuid.New()
	if err := s.repo.Insert(ctx, runtimemapper.ToNewEvent(id, req)); err != nil {
		s.log.AppError(msg.OutboxInsertFailedLog, err, com.EventType, req.EventType)
		return uuid.Nil, err
	}
	return id, nil
}

func (s *service) ListPending(ctx context.Context, limit int) ([]*runtimedto.PendingEvent, error) {
	repoEvents, err := s.repo.ListPending(ctx, limit)
	if err != nil {
		s.log.AppError(msg.OutboxListPendingFailedLog, err, com.Limit, limit)
		return nil, err
	}

	result := make([]*runtimedto.PendingEvent, 0, len(repoEvents))
	for _, e := range repoEvents {
		result = append(result, runtimemapper.ToPendingEvent(e))
	}
	return result, nil
}

func (s *service) MarkSent(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.MarkSent(ctx, id); err != nil {
		s.log.AppError(msg.OutboxMarkSentFailedLog, err, com.OutboxID, id)
		return err
	}
	return nil
}

func (s *service) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string, maxAttempts int) error {
	if err := s.repo.MarkFailed(ctx, id, errMsg, maxAttempts); err != nil {
		s.log.AppError(msg.OutboxMarkFailedFailedLog, err, com.OutboxID, id, com.MaxAttempts, maxAttempts)
		return err
	}

	s.log.AppWarn(msg.OutboxDeliveryFailureRegisteredLog,
		com.OutboxID, id,
		com.MaxAttempts, maxAttempts,
		com.Error, errMsg,
	)
	return nil
}

func (s *service) DeleteOlderThan(ctx context.Context, status string, before time.Time) (int64, error) {
	deleted, err := s.repo.DeleteOlderThan(ctx, status, before)
	if err != nil {
		s.log.AppError(msg.OutboxDeleteOlderThanFailedLog, err, com.Status, status)
		return 0, err
	}
	return deleted, nil
}
