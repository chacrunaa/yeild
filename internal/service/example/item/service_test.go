package item

import (
	"context"
	"testing"

	config "template-service/internal/bootstrap/data"
	"template-service/internal/infrastructure/database/postgres/transaction"
	exampledto "template-service/internal/infrastructure/integration/inbound/http/dto/example"
	runtimedto "template-service/internal/infrastructure/integration/outbound/domains/runtime/dto"
	itemRepo "template-service/internal/repository/example/item"
	"template-service/internal/utils"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeItemRepo is a test-controlled implementation of itemRepo.Repository.
type fakeItemRepo struct {
	inserted *itemRepo.NewItem
	stored   *itemRepo.Item
}

func (f *fakeItemRepo) Insert(_ context.Context, item *itemRepo.NewItem) error {
	f.inserted = item
	f.stored = &itemRepo.Item{ID: item.ID, Name: item.Name, Status: item.Status}
	return nil
}
func (f *fakeItemRepo) GetByID(_ context.Context, id uuid.UUID) (*itemRepo.Item, error) {
	if f.stored != nil && f.stored.ID == id {
		return f.stored, nil
	}
	return nil, nil
}
func (f *fakeItemRepo) List(context.Context, itemRepo.ListParams) ([]*itemRepo.Item, error) {
	return nil, nil
}
func (f *fakeItemRepo) Count(context.Context, string) (int, error) { return 0, nil }

// fakeRuntimeClient records the enqueuing of an event in the outbox.
type fakeRuntimeClient struct {
	enqueued *runtimedto.PublishOutboxEventRequest
}

func (f *fakeRuntimeClient) PublishOutboxEvent(_ context.Context, req *runtimedto.PublishOutboxEventRequest) (uuid.UUID, error) {
	f.enqueued = req
	return uuid.New(), nil
}
func (f *fakeRuntimeClient) ConfirmOutboxDelivered(context.Context, uuid.UUID) error { return nil }

// TestCreate_PersistsPublishesAndEnqueues verifies the full happy path of entity
// creation: a record in the DB and enqueuing in the outbox.
func TestCreate_PersistsPublishesAndEnqueues(t *testing.T) {
	// ARRANGE
	repo := &fakeItemRepo{}
	runtime := &fakeRuntimeClient{}
	svc := NewService(config.PaginationConfig{}, repo, runtime, &transaction.TxManager{}, utils.NopLogger())

	// ACT
	view, err := svc.Create(
		utils.ContextWithFakeTx(context.Background()),
		uuid.New(),
		exampledto.CreateItemRequest{Name: "demo", Status: "active"},
	)

	// ASSERT
	require.NoError(t, err)
	require.NotNil(t, view)
	assert.Equal(t, "demo", view.Name)
	assert.Equal(t, "active", view.Status)
	require.NotNil(t, repo.inserted)
	require.NotNil(t, runtime.enqueued, "an event should be enqueued in the outbox")
	assert.Equal(t, "example.item.created", runtime.enqueued.EventType)
}

// TestCreate_InvalidStatus verifies rejection of an invalid status.
func TestCreate_InvalidStatus(t *testing.T) {
	svc := NewService(config.PaginationConfig{}, &fakeItemRepo{}, &fakeRuntimeClient{}, &transaction.TxManager{}, utils.NopLogger())

	_, err := svc.Create(context.Background(), uuid.New(), exampledto.CreateItemRequest{Name: "x", Status: "bogus"})

	require.Error(t, err)
}
