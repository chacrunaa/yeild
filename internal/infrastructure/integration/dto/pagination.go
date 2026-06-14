package dto

// Pagination — metadata for offset-based pagination of a list.
type Pagination struct {
	Total   int `json:"total"`    // Total — total number of records.
	Page    int `json:"page"`     // Page — current page.
	PerPage int `json:"per_page"` // PerPage — page size.
	Pages   int `json:"pages"`    // Pages — total number of pages.
}

// CursorPagination — metadata for cursor-based pagination of append-only lists.
type CursorPagination struct {
	NextCursor *string `json:"next_cursor"` // NextCursor — opaque cursor for the next page; nil if there is no more data.
	HasMore    bool    `json:"has_more"`    // HasMore — indicates whether a next page exists.
}
