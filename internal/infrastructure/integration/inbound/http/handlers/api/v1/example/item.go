package example

import (
	"net/http"

	com "template-service/internal/constants/technical"
	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	exampledto "template-service/internal/infrastructure/integration/inbound/http/dto/example"
	"template-service/internal/infrastructure/integration/inbound/http/response"
	"template-service/internal/infrastructure/logger"
	itemSvc "template-service/internal/service/example/item"

	"github.com/google/uuid"
)

// HandlerItem handles HTTP requests to the example.Item entity.
type HandlerItem struct {
	log     *logger.Logger
	service itemSvc.Service
}

// NewItemHandler creates a handler for the example.Item entity.
func NewItemHandler(log *logger.Logger, service itemSvc.Service) *HandlerItem {
	return &HandlerItem{log: log, service: service}
}

// CreateItem creates a new entity.
// @Summary Create an example entity
// @Description Creates an example.Item, publishes a domain event to audit and enqueues a notification into the outbox
// @Tags example
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body exampledto.CreateItemRequest true "Entity data"
// @Success 201 {object} dto.SuccessResponse{data=exampledto.ItemView}
// @Failure 400 {object} dto.ErrorResponse "Invalid request body"
// @Failure 403 {object} dto.ErrorResponse "Insufficient permissions"
// @Router /api/v1/example/items [post]
func (h *HandlerItem) CreateItem(w http.ResponseWriter, r *http.Request, req *exampledto.CreateItemRequest) {
	userCtx, ok := contexthttp.RequireUserContext(w, r)
	if !ok {
		return
	}

	result, err := h.service.Create(r.Context(), userCtx.GetUserID(), *req)
	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteSuccessResponse(w, http.StatusCreated, result)
	h.log.HTTPRequestFinished(r, http.StatusCreated, com.UserId, userCtx.GetUserID())
}

// GetItem returns an entity by its identifier.
// @Summary Get an example entity
// @Description Returns an example.Item by its identifier
// @Tags example
// @Security BearerAuth
// @Produce json
// @Param itemId path string true "Entity UUID"
// @Success 200 {object} dto.SuccessResponse{data=exampledto.ItemView}
// @Failure 400 {object} dto.ErrorResponse "Invalid UUID"
// @Failure 404 {object} dto.ErrorResponse "Entity not found"
// @Router /api/v1/example/items/{itemId} [get]
func (h *HandlerItem) GetItem(w http.ResponseWriter, r *http.Request, itemID uuid.UUID) {
	result, err := h.service.Get(r.Context(), itemID)
	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteSuccessResponse(w, http.StatusOK, result)
	h.log.HTTPRequestFinished(r, http.StatusOK, com.ItemID, itemID)
}

// ListItems returns a page of entities.
// @Summary List example entities
// @Description Returns a page of example.Item with status filtering and pagination
// @Tags example
// @Security BearerAuth
// @Produce json
// @Param status query string false "Filter by status" Enums(draft,active,archived)
// @Param page query int false "Page" minimum(1) default(1)
// @Param per_page query int false "Page size" minimum(1) default(20)
// @Success 200 {object} dto.SuccessResponse{data=exampledto.ListItemsResponse}
// @Failure 400 {object} dto.ErrorResponse "Invalid query parameters"
// @Router /api/v1/example/items [get]
func (h *HandlerItem) ListItems(w http.ResponseWriter, r *http.Request, req *exampledto.ListItemsRequest) {
	result, err := h.service.List(r.Context(), *req)
	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteSuccessResponse(w, http.StatusOK, result)
	h.log.HTTPRequestFinished(r, http.StatusOK)
}
