package job

import (
	"context"
	config "template-service/internal/bootstrap/data"
	runtimeenums "template-service/internal/constants/business/runtime/enums/codes"
	jobs2 "template-service/internal/constants/business/runtime/enums/domain/jobs"
	"template-service/internal/constants/business/runtime/message"
	com "template-service/internal/constants/technical"
	systemenums "template-service/internal/constants/technical/system/enums/codes"
	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	jobdto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime/job"
	"template-service/internal/infrastructure/integration/inbound/http/response"
	"template-service/internal/infrastructure/logger"
	"template-service/internal/jobs/launcher"
	runtimemapper "template-service/internal/mappers/runtime"
	jobRepo "template-service/internal/repository/runtime/job"
	jobLockRepo "template-service/internal/repository/runtime/job_lock"
	"template-service/internal/utils"

	"github.com/google/uuid"
)

type service struct {
	pagination config.PaginationConfig
	jobs       jobRepo.Repository
	jobLocks   jobLockRepo.Repository
	launcher   launcher.Launcher
	log        *logger.Logger
}

func NewService(
	pagination config.PaginationConfig,
	jobs jobRepo.Repository,
	jobLocks jobLockRepo.Repository,
	launcher launcher.Launcher,
	log *logger.Logger,
) Service {
	return &service{
		pagination: pagination,
		jobs:       jobs,
		jobLocks:   jobLocks,
		launcher:   launcher,
		log:        log,
	}
}

func (s *service) ListJobs(ctx context.Context, actorID uuid.UUID, actorRole contexthttp.RoleType, req jobdto.ListJobsRequest) (*jobdto.ListJobsResponse, error) {
	s.log.AppInfo(message.JobListStartedLog, com.UserId, actorID)
	_ = actorRole

	page, perPage, err := utils.ResolvePagination(s.pagination, req.Page, req.PerPage)
	if err != nil {
		s.log.AppWarn(message.JobLogPaginationInvalid, com.UserId, actorID)
		return nil, response.EmitError(systemenums.ValidationFailed)
	}

	params := runtimemapper.ToListJobsParams(req, page, perPage)

	items, err := s.jobs.List(ctx, params)
	if err != nil {
		s.log.AppError(message.JobLogListFailed, err)
		return nil, response.EmitError(runtimeenums.JobLoadFailed)
	}

	total, err := s.jobs.Count(ctx, params)
	if err != nil {
		s.log.AppError(message.JobLogListFailed, err)
		return nil, response.EmitError(runtimeenums.JobLoadFailed)
	}

	locks, err := s.jobLocks.ListActive(ctx)
	if err != nil {
		s.log.AppError(message.JobLogLockListFailed, err)
		return nil, response.EmitError(runtimeenums.JobLoadFailed)
	}

	s.log.AppInfo(message.JobListSuccessLog, com.UserId, actorID)
	return runtimemapper.ToListJobsResponse(items, locks, total, page, perPage), nil
}

func (s *service) GetJob(ctx context.Context, actorID uuid.UUID, actorRole contexthttp.RoleType, jobID uuid.UUID) (*jobdto.GetJobResponse, error) {
	s.log.AppInfo(message.JobGetStartedLog, com.UserId, actorID, com.JobID, jobID)
	_ = actorRole

	item, err := s.jobs.FindByID(ctx, jobID)
	if err != nil {
		s.log.AppError(message.JobLogGetFailed, err, com.JobID, jobID)
		return nil, response.EmitError(runtimeenums.JobLoadFailed)
	}
	if item == nil {
		s.log.AppWarn(message.JobNotFoundLog, com.JobID, jobID)
		return nil, response.EmitError(runtimeenums.JobNotFound)
	}

	s.log.AppInfo(message.JobGetSuccessLog, com.UserId, actorID, com.JobID, jobID)
	return runtimemapper.ToGetJobResponse(item), nil
}

func (s *service) RerunJob(ctx context.Context, actorID uuid.UUID, actorRole contexthttp.RoleType, jobType string, req jobdto.RerunJobRequest) (*jobdto.RerunJobResponse, error) {
	s.log.AppInfo(message.JobRerunStartedLog, com.UserId, actorID, com.JobType, jobType)
	_ = actorRole

	if !jobs2.RuntimeJobType(jobType).IsKnown() {
		s.log.AppWarn(message.JobUnknownTypeLog, com.JobType, jobType)
		return nil, response.EmitError(runtimeenums.JobUnknownType)
	}

	targetDate, err := parseTargetDate(req.Date)
	if err != nil {
		s.log.AppWarn(message.JobInvalidDateLog, com.JobType, jobType)
		return nil, response.EmitError(systemenums.ValidationDate)
	}

	locked, err := s.jobLocks.IsLocked(ctx, jobType)
	if err != nil {
		s.log.AppError(message.JobLogLockCheckFailed, err, com.JobType, jobType)
		return nil, response.EmitError(runtimeenums.JobRerunFailed)
	}
	if locked {
		s.log.AppWarn(message.JobAlreadyRunningLog, com.JobType, jobType)
		return nil, response.EmitError(runtimeenums.JobAlreadyRunning)
	}

	jobRun, err := s.jobs.CreateRunning(ctx, jobType, targetDate)
	if err != nil {
		s.log.AppError(message.JobLogCreateFailed, err, com.JobType, jobType)
		return nil, response.EmitError(runtimeenums.JobRerunFailed)
	}

	if err := s.launcher.Start(jobType, req.Date, &jobRun.ID); err != nil {
		s.log.AppError(message.JobLogRerunStartFailed, err, com.JobType, jobType, com.JobID, jobRun.ID)
		_ = s.jobs.MarkFailed(context.Background(), jobRun.ID, err.Error())
		return nil, response.EmitError(runtimeenums.JobRerunFailed)
	}

	s.log.AppInfo(message.JobRerunSuccessLog, com.UserId, actorID, com.JobType, jobType, com.JobID, jobRun.ID)
	return runtimemapper.ToRerunJobResponse(jobRun), nil
}

func (s *service) UpdateMetrics(ctx context.Context, jobID uuid.UUID, processedAccounts int, errorCount int) error {
	if err := s.jobs.UpdateMetrics(ctx, jobID, processedAccounts, errorCount); err != nil {
		s.log.AppError(message.JobLogMetricsUpdateFailed, err, com.JobID, jobID)
		return err
	}

	return nil
}
