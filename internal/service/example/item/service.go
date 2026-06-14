package item

import (
	"context"

	config "template-service/internal/bootstrap/data"
	exenums "template-service/internal/constants/business/example/enums/codes"
	statusenum "template-service/internal/constants/business/example/enums/domain"
	exmsg "template-service/internal/constants/business/example/message"
	com "template-service/internal/constants/technical"
	"template-service/internal/infrastructure/database/postgres/transaction"
	exampledto "template-service/internal/infrastructure/integration/inbound/http/dto/example"
	"template-service/internal/infrastructure/integration/inbound/http/response"
	runtimedomains "template-service/internal/infrastructure/integration/outbound/domains/runtime"
	"template-service/internal/infrastructure/logger"
	examplemapper "template-service/internal/mappers/example"
	itemRepo "template-service/internal/repository/example/item"
	"template-service/internal/utils"

	"github.com/google/uuid"
)

type service struct {
	pagination config.PaginationConfig
	repo       itemRepo.Repository
	runtime    runtimedomains.Client
	txManager  *transaction.TxManager
	log        *logger.Logger
}

// NewService creates a service for the reference example domain.
func NewService(
	pagination config.PaginationConfig,
	repo itemRepo.Repository,
	runtime runtimedomains.Client,
	txManager *transaction.TxManager,
	log *logger.Logger,
) Service {
	return &service{
		pagination: pagination,
		repo:       repo,
		runtime:    runtime,
		txManager:  txManager,
		log:        log,
	}
}

func (s *service) Create(ctx context.Context, actorID uuid.UUID, req exampledto.CreateItemRequest) (*exampledto.ItemView, error) {
	s.log.AppInfo(exmsg.ItemCreateStartedLog)

	status := statusenum.ItemStatus(req.Status)
	if req.Status == "" {
		status = statusenum.ItemStatusDraft
	}
	if !status.IsValid() {
		return nil, response.EmitError(exenums.ItemStatusInvalid)
	}

	id := uuid.New()
	if err := s.createInTx(ctx, id, actorID, req.Name, status); err != nil {
		return nil, response.EnsureAppError(err, exenums.ItemCreateFailed)
	}

	view, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	s.log.AppInfo(exmsg.ItemCreateSuccessLog, com.ItemID, id)
	return view, nil
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*exampledto.ItemView, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.log.AppError(exmsg.ItemGetFailedLog, err, com.ItemID, id)
		return nil, response.EmitError(exenums.ItemLoadFailed)
	}
	if item == nil {
		return nil, response.EmitError(exenums.ItemNotFound)
	}

	view := examplemapper.ToItemView(item)
	return &view, nil
}

func (s *service) List(ctx context.Context, req exampledto.ListItemsRequest) (*exampledto.ListItemsResponse, error) {
	page, perPage, err := utils.ResolvePagination(s.pagination, req.Page, req.PerPage)
	if err != nil {
		return nil, response.EmitError(exenums.ItemListFailed)
	}

	total, err := s.repo.Count(ctx, req.Status)
	if err != nil {
		s.log.AppError(exmsg.ItemListFailedLog, err, com.Status, req.Status)
		return nil, response.EmitError(exenums.ItemListFailed)
	}

	items, err := s.repo.List(ctx, itemRepo.ListParams{
		Status: req.Status,
		Limit:  perPage,
		Offset: (page - 1) * perPage,
	})
	if err != nil {
		s.log.AppError(exmsg.ItemListFailedLog, err, com.Status, req.Status)
		return nil, response.EmitError(exenums.ItemListFailed)
	}

	return examplemapper.ToListItemsResponse(items, total, page, perPage), nil
}
