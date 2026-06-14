package jobdto

// RerunJobRequest is the request body of POST /api/v1/runtime/jobs/{jobType}/rerun.
type RerunJobRequest struct {
	Date *string `json:"date,omitempty"` // Date is the optional business window date for the rerun (for date-bound jobs).
}
