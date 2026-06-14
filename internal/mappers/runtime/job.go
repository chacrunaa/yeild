package runtimemapper

import (
	dto "template-service/internal/infrastructure/integration/inbound/http/dto"
	jobdto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime/job"
	jobRepo "template-service/internal/repository/runtime/job"
	jobLockRepo "template-service/internal/repository/runtime/job_lock"
	"template-service/internal/utils"
	"time"
)

// ToListJobsParams builds the repository params for reading the run log.
func ToListJobsParams(req jobdto.ListJobsRequest, page, perPage int) jobRepo.ListParams {
	params := jobRepo.ListParams{
		Page:    page,
		PerPage: perPage,
	}

	if req.JobType != "" {
		params.JobType = &req.JobType
	}
	if req.Status != "" {
		params.Status = &req.Status
	}

	return params
}

// ToListJobsResponse builds the response DTO for the list of background job runs.
func ToListJobsResponse(jobs []*jobRepo.Job, locks []*jobLockRepo.Lock, total, page, perPage int) *jobdto.ListJobsResponse {
	items := make([]jobdto.JobListItem, 0, len(jobs))
	for _, item := range jobs {
		items = append(items, jobdto.JobListItem{
			ID:                item.ID,
			JobType:           item.JobType,
			Status:            item.Status,
			StartedAt:         item.StartedAt,
			FinishedAt:        item.FinishedAt,
			DurationSeconds:   durationSeconds(item),
			ProcessedItems: item.ProcessedItems,
			ErrorCount:        item.ErrorCount,
			TargetDate:        formatDate(item.TargetDate),
		})
	}

	lockItems := make([]jobdto.JobLockItem, 0, len(locks))
	for _, lock := range locks {
		lockItems = append(lockItems, jobdto.JobLockItem{
			JobType:     lock.JobType,
			LockedUntil: lock.LockedUntil,
		})
	}

	return &jobdto.ListJobsResponse{
		Data:  items,
		Locks: lockItems,
		Pagination: dto.Pagination{
			Total:   total,
			Page:    page,
			PerPage: perPage,
			Pages:   utils.CalculateTotalPages(total, perPage),
		},
	}
}

// ToGetJobResponse builds the card DTO for a specific run.
func ToGetJobResponse(job *jobRepo.Job) *jobdto.GetJobResponse {
	return &jobdto.GetJobResponse{
		ID:                job.ID,
		JobType:           job.JobType,
		Status:            job.Status,
		StartedAt:         job.StartedAt,
		FinishedAt:        job.FinishedAt,
		ProcessedItems: job.ProcessedItems,
		ErrorCount:        job.ErrorCount,
		TargetDate:        formatDate(job.TargetDate),
		ErrorMessage:      job.ErrorMessage,
	}
}

// ToRerunJobResponse builds the DTO for a successful manual rerun.
func ToRerunJobResponse(job *jobRepo.Job) *jobdto.RerunJobResponse {
	return &jobdto.RerunJobResponse{
		JobID:     job.ID,
		JobType:   job.JobType,
		Status:    job.Status,
		StartedAt: job.StartedAt,
	}
}

func durationSeconds(job *jobRepo.Job) *int {
	if job.StartedAt == nil || job.FinishedAt == nil {
		return nil
	}

	seconds := int(job.FinishedAt.Sub(*job.StartedAt).Seconds())
	return &seconds
}

func formatDate(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := value.Format("2006-01-02")
	return &formatted
}
