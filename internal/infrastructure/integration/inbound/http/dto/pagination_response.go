package dto

import shareddto "template-service/internal/infrastructure/integration/dto"

// Pagination is the shared alias for offset pagination at the inbound HTTP boundary.
type Pagination = shareddto.Pagination

// CursorPagination is the shared alias for cursor pagination at the inbound HTTP boundary.
type CursorPagination = shareddto.CursorPagination
