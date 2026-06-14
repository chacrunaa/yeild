package job

// ListParams describes the filters and pagination of the run list.
type ListParams struct {
	JobType *string // JobType is an optional filter by the canonical background job name.
	Status  *string // Status is an optional filter by the run execution status.
	Page    int     // Page is the page number of the list result.
	PerPage int     // PerPage is the page size of the list result.
}
