package jobdto

// ListJobsRequest is the query parameters of GET /api/v1/runtime/jobs.
type ListJobsRequest struct {
	JobType string `form:"job_type" validate:"omitempty,max=100"`                                            // JobType filters by background task type.
	Status  string `form:"status" validate:"omitempty,oneof=running completed completed_with_errors failed"` // Status filters by run status.
	Page    int    `form:"page" validate:"omitempty,min=1"`                                                  // Page is the list page number.
	PerPage int    `form:"per_page" validate:"omitempty,min=1"`                                              // PerPage is the list page size.
}
