package idempotency_key

import (
	"context"
	"testing"
	"time"

	repo "template-service/internal/repository/runtime/idempotency_key"
	"template-service/internal/utils"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRepo struct {
	deleteExpired func(context.Context, time.Time) (int64, error)
}

func (f *fakeRepo) Get(context.Context, string, string) (*repo.Entry, error) { return nil, nil }
func (f *fakeRepo) Insert(context.Context, *repo.Entry) error                { return nil }
func (f *fakeRepo) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	if f.deleteExpired != nil {
		return f.deleteExpired(ctx, before)
	}
	return 0, nil
}
func (f *fakeRepo) SetResource(context.Context, string, string, uuid.UUID) error { return nil }

func TestDeleteExpired_Success(t *testing.T) {
	now := time.Now()
	svc := NewService(&fakeRepo{
		deleteExpired: func(_ context.Context, before time.Time) (int64, error) {
			assert.Equal(t, now, before)
			return 7, nil
		},
	}, utils.NopLogger())

	deleted, err := svc.DeleteExpired(context.Background(), now)

	require.NoError(t, err)
	assert.Equal(t, int64(7), deleted)
}

func TestDeleteExpired_RepoError(t *testing.T) {
	svc := NewService(&fakeRepo{
		deleteExpired: func(context.Context, time.Time) (int64, error) {
			return 0, assert.AnError
		},
	}, utils.NopLogger())

	deleted, err := svc.DeleteExpired(context.Background(), time.Now())

	require.Error(t, err)
	assert.Equal(t, int64(0), deleted)
}
