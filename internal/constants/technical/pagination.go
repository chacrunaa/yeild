package technical

const (
	EmptyPage          = 0   // Default page value in the request (not set)
	DefaultPage        = 1   // Default page
	DefaultPageSize    = 20  // Default page size
	MaxPageSize        = 100 // Maximum allowed page size
	DefaultCursorLimit = 100 // Default page size for cursor-based pagination
	MaxCursorLimit     = 500 // Maximum allowed page size for cursor-based pagination

	// ListSort* — allowed list sort keys (sort query parameter).
	ListSortCreatedAt           = "created_at"
	ListSortExternalAccountCode = "external_account_code"
	ListSortStatus              = "status"

	// ListOrder* — allowed sort directions (order query parameter).
	ListOrderAsc  = "asc"
	ListOrderDesc = "desc"

	DefaultListSort  = ListSortCreatedAt // Default sort field
	DefaultListOrder = ListOrderDesc     // Default sort direction
)
