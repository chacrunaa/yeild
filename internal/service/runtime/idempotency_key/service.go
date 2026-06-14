package idempotency_key

import (
	"context"
	"time"

	"template-service/internal/infrastructure/logger"
	idempotencyKeyRepo "template-service/internal/repository/runtime/idempotency_key"
)

type service struct {
	repo idempotencyKeyRepo.Repository
	log  *logger.Logger
}

// NewService creates a service for working with runtime.idempotency_key.
func NewService(repo idempotencyKeyRepo.Repository, log *logger.Logger) Service {
	return &service{repo: repo, log: log}
}

func (s *service) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	return s.repo.DeleteExpired(ctx, before)
}
