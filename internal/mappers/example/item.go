package examplemapper

import (
	"encoding/json"

	dto "template-service/internal/infrastructure/integration/inbound/http/dto"
	exampledto "template-service/internal/infrastructure/integration/inbound/http/dto/example"
	itemRepo "template-service/internal/repository/example/item"
	"template-service/internal/utils"

	"github.com/google/uuid"
)

// ToNewItem assembles the insert-side entity from a validated request.
func ToNewItem(id uuid.UUID, name, status string) *itemRepo.NewItem {
	return &itemRepo.NewItem{
		ID:     id,
		Name:   name,
		Status: status,
	}
}

// ToItemView converts an entity into its API representation.
func ToItemView(item *itemRepo.Item) exampledto.ItemView {
	return exampledto.ItemView{
		ID:        item.ID,
		Name:      item.Name,
		Status:    item.Status,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

// ToItemViews converts a list of entities into a list of representations.
func ToItemViews(items []*itemRepo.Item) []exampledto.ItemView {
	views := make([]exampledto.ItemView, 0, len(items))
	for _, it := range items {
		views = append(views, ToItemView(it))
	}
	return views
}

// ToListItemsResponse assembles the full entity list response together with the
// offset-pagination metadata. Assembling the list response is the mapper layer's
// responsibility (audit/runtime reference); the service only passes the data and page parameters.
func ToListItemsResponse(items []*itemRepo.Item, total, page, perPage int) *exampledto.ListItemsResponse {
	return &exampledto.ListItemsResponse{
		Data: ToItemViews(items),
		Pagination: dto.Pagination{
			Total:   total,
			Page:    page,
			PerPage: perPage,
			Pages:   utils.CalculateTotalPages(total, perPage),
		},
	}
}

// ItemCreatedPayload is the payload of the domain/outbox event emitted when an entity is created.
type ItemCreatedPayload struct {
	ItemID string `json:"item_id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// ToItemCreatedPayload serializes the payload of the entity-creation event.
func ToItemCreatedPayload(id uuid.UUID, name, status string) (json.RawMessage, error) {
	return json.Marshal(ItemCreatedPayload{
		ItemID: id.String(),
		Name:   name,
		Status: status,
	})
}
