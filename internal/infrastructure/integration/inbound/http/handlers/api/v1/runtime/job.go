package runtime

import (
	com "template-service/internal/constants/technical"
	"template-service/internal/infrastructure/integration/inbound/http/contexthttp"
	jobdto "template-service/internal/infrastructure/integration/inbound/http/dto/runtime/job"
	"template-service/internal/infrastructure/integration/inbound/http/response"
	"template-service/internal/infrastructure/logger"
	jobSvc "template-service/internal/service/runtime/job"
	"net/http"

	"github.com/google/uuid"
)

// HandlerJob handles HTTP requests to the background job run log.
type HandlerJob struct {
	log     *logger.Logger
	service jobSvc.Service
}

// NewJobHandler creates a handler for background job runs.
func NewJobHandler(log *logger.Logger, service jobSvc.Service) *HandlerJob {
	return &HandlerJob{log: log, service: service}
}

// ListJobs returns a list of background job runs.
// @Summary Get the list of background job runs
// @Description Returns the background job run log, active locks and pagination
// @Tags runtime
// @Security BearerAuth
// @Produce json
// @Param job_type query string false "Filter by job type"
// @Param status query string false "Filter by status" Enums(running,completed,completed_with_errors,failed)
// @Param page query int false "Page" minimum(1) default(1)
// @Param per_page query int false "Page size" minimum(1) default(20)
// @Success 200 {object} dto.SuccessResponse{data=jobdto.ListJobsResponse}
// @Failure 400 {object} dto.ErrorResponse "Invalid query parameters"
// @Failure 403 {object} dto.ErrorResponse "Insufficient permissions"
// @Router /api/v1/runtime/jobs [get]
func (h *HandlerJob) ListJobs(w http.ResponseWriter, r *http.Request, req *jobdto.ListJobsRequest) {
	userCtx, ok := contexthttp.RequireUserContext(w, r)
	if !ok {
		return
	}

	result, err := h.service.ListJobs(r.Context(), userCtx.GetUserID(), userCtx.GetRole(), *req)
	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteSuccessResponse(w, http.StatusOK, result)
	h.log.HTTPRequestFinished(r, http.StatusOK, com.UserId, userCtx.GetUserID())
}

// GetJob returns the details of a specific run.
// @Summary Get a background job run
// @Description Returns the detailed card of a specific background job run by jobId
// @Tags runtime
// @Security BearerAuth
// @Produce json
// @Param jobId path string true "Run UUID"
// @Success 200 {object} dto.SuccessResponse{data=jobdto.GetJobResponse}
// @Failure 400 {object} dto.ErrorResponse "Invalid UUID"
// @Failure 403 {object} dto.ErrorResponse "Insufficient permissions"
// @Failure 404 {object} dto.ErrorResponse "Run not found"
// @Router /api/v1/runtime/jobs/{jobId} [get]
func (h *HandlerJob) GetJob(
	w http.ResponseWriter,
	r *http.Request,
	jobID uuid.UUID,
) {
	userCtx, ok := contexthttp.RequireUserContext(w, r)
	if !ok {
		return
	}

	result, err := h.service.GetJob(r.Context(), userCtx.GetUserID(), userCtx.GetRole(), jobID)
	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteSuccessResponse(w, http.StatusOK, result)
	h.log.HTTPRequestFinished(r, http.StatusOK, com.UserId, userCtx.GetUserID())
}

// RerunJob triggers a background job manually.
// @Summary Re-run a background job
// @Description Checks permission and the active lock, then initiates a manual rerun of the selected job type
// @Tags runtime
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param jobType path string true "Background job type"
// @Param request body jobdto.RerunJobRequest false "Manual rerun options"
// @Success 202 {object} dto.SuccessResponse{data=jobdto.RerunJobResponse}
// @Failure 400 {object} dto.ErrorResponse "Invalid request body or date"
// @Failure 403 {object} dto.ErrorResponse "Insufficient permissions"
// @Failure 404 {object} dto.ErrorResponse "Unknown job type"
// @Failure 409 {object} dto.ErrorResponse "Job is already running"
// @Router /api/v1/runtime/jobs/{jobType}/rerun [post]
func (h *HandlerJob) RerunJob(
	w http.ResponseWriter,
	r *http.Request,
	jobType string,
	req *jobdto.RerunJobRequest,
) {
	userCtx, ok := contexthttp.RequireUserContext(w, r)
	if !ok {
		return
	}

	result, err := h.service.RerunJob(r.Context(), userCtx.GetUserID(), userCtx.GetRole(), jobType, *req)
	if err != nil {
		response.WriteError(w, err)
		return
	}

	response.WriteSuccessResponse(w, http.StatusAccepted, result)
	h.log.HTTPRequestFinished(r, http.StatusAccepted, com.UserId, userCtx.GetUserID())
}
