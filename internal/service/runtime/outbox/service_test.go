package outbox

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	runtimedto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime"
	repo "template-service/internal/repository/runtime/outbox"
	"template-service/internal/utils"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRepo struct {
	insert          func(context.Context, *repo.NewEvent) error
	listPending     func(context.Context, int) ([]*repo.PendingEvent, error)
	markSent        func(context.Context, uuid.UUID) error
	markFailed      func(context.Context, uuid.UUID, string, int) error
	deleteOlderThan func(context.Context, string, time.Time) (int64, error)
}

func (f *fakeRepo) Insert(ctx context.Context, event *repo.NewEvent) error {
	if f.insert != nil {
		return f.insert(ctx, event)
	}
	return nil
}
func (f *fakeRepo) ListPending(ctx context.Context, limit int) ([]*repo.PendingEvent, error) {
	if f.listPending != nil {
		return f.listPending(ctx, limit)
	}
	return nil, nil
}
func (f *fakeRepo) MarkSent(ctx context.Context, id uuid.UUID) error {
	if f.markSent != nil {
		return f.markSent(ctx, id)
	}
	return nil
}
func (f *fakeRepo) MarkFailed(ctx context.Context, id uuid.UUID, errMsg string, maxAttempts int) error {
	if f.markFailed != nil {
		return f.markFailed(ctx, id, errMsg, maxAttempts)
	}
	return nil
}
func (f *fakeRepo) DeleteOlderThan(ctx context.Context, status string, before time.Time) (int64, error) {
	if f.deleteOlderThan != nil {
		return f.deleteOlderThan(ctx, status, before)
	}
	return 0, nil
}

func TestInsert_NilRequest(t *testing.T) {
	svc := NewService(&fakeRepo{}, utils.NopLogger())

	id, err := svc.Insert(context.Background(), nil)

	require.NoError(t, err)
	assert.Equal(t, uuid.Nil, id)
}

func TestInsert_Success(t *testing.T) {
	channel := "telegram"
	target := "chat-1"
	payload := json.RawMessage(`{"ok":true}`)
	svc := NewService(&fakeRepo{
		insert: func(_ context.Context, event *repo.NewEvent) error {
			require.NotNil(t, event)
			assert.Equal(t, "notification.created", event.EventType)
			assert.Equal(t, &channel, event.Channel)
			assert.Equal(t, &target, event.Target)
			assert.Equal(t, payload, event.Payload)
			assert.NotEqual(t, uuid.Nil, event.ID)
			return nil
		},
	}, utils.NopLogger())

	id, err := svc.Insert(context.Background(), &runtimedto.InsertRequest{
		EventType: "notification.created",
		Channel:   &channel,
		Target:    &target,
		Payload:   payload,
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)
}

func TestListPending_MapsRepoEvents(t *testing.T) {
	payload := json.RawMessage(`{"n":1}`)
	id := uuid.New()
	svc := NewService(&fakeRepo{
		listPending: func(_ context.Context, limit int) ([]*repo.PendingEvent, error) {
			assert.Equal(t, 10, limit)
			return []*repo.PendingEvent{{
				ID:        id,
				EventType: "event",
				Payload:   payload,
				Attempt:   2,
			}}, nil
		},
	}, utils.NopLogger())

	events, err := svc.ListPending(context.Background(), 10)

	require.NoError(t, err)
	require.Len(t, events, 1)
	assert.Equal(t, id, events[0].ID)
	assert.Equal(t, "event", events[0].EventType)
	assert.Equal(t, payload, events[0].Payload)
	assert.Equal(t, 2, events[0].Attempt)
}

func TestMarkFailed_PassesArgs(t *testing.T) {
	id := uuid.New()
	svc := NewService(&fakeRepo{
		markFailed: func(_ context.Context, gotID uuid.UUID, errMsg string, maxAttempts int) error {
			assert.Equal(t, id, gotID)
			assert.Equal(t, "boom", errMsg)
			assert.Equal(t, 5, maxAttempts)
			return nil
		},
	}, utils.NopLogger())

	err := svc.MarkFailed(context.Background(), id, "boom", 5)

	require.NoError(t, err)
}

func TestDeleteOlderThan_Success(t *testing.T) {
	now := time.Now()
	svc := NewService(&fakeRepo{
		deleteOlderThan: func(_ context.Context, status string, before time.Time) (int64, error) {
			assert.Equal(t, "sent", status)
			assert.Equal(t, now, before)
			return 3, nil
		},
	}, utils.NopLogger())

	deleted, err := svc.DeleteOlderThan(context.Background(), "sent", now)

	require.NoError(t, err)
	assert.Equal(t, int64(3), deleted)
}
