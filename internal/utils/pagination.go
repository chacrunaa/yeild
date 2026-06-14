package utils

import (
	config "template-service/internal/bootstrap/data"
	msg "template-service/internal/constants/technical/system/message"
	"fmt"
)

// NormalizePagination normalizes pagination parameters
func NormalizePagination(cfg config.PaginationConfig, page, pageSize int) (int, int) {
	if page <= cfg.EmptyPage {
		page = cfg.DefaultPage
	}
	if pageSize <= cfg.EmptyPage || pageSize > cfg.MaxPageSize {
		pageSize = cfg.DefaultPageSize
	}
	return page, pageSize
}

// ValidatePagination validates pagination parameters
func ValidatePagination(cfg config.PaginationConfig, page, pageSize int) error {
	if page < cfg.DefaultPage {
		return fmt.Errorf(msg.PaginationInvalidPageLog, cfg.DefaultPage)
	}

	if pageSize < cfg.DefaultPage || pageSize > cfg.MaxPageSize {
		return fmt.Errorf(msg.PaginationInvalidPageSizeLog, cfg.DefaultPage, cfg.MaxPageSize)
	}

	return nil
}

// ResolvePagination normalizes pagination parameters and verifies their validity.
func ResolvePagination(cfg config.PaginationConfig, page, pageSize int) (int, int, error) {
	normalizedPage, normalizedPageSize := NormalizePagination(cfg, page, pageSize)
	if err := ValidatePagination(cfg, normalizedPage, normalizedPageSize); err != nil {
		return 0, 0, err
	}
	return normalizedPage, normalizedPageSize, nil
}

// CalculateTotalPages computes the total number of pages
func CalculateTotalPages(total, pageSize int) int {
	if total <= 0 || pageSize <= 0 {
		return 0
	}

	return (total + pageSize - 1) / pageSize
}

// ClampLimit normalizes limit to the bounds: raw <= 0 → defaultLimit,
// raw > maxLimit → maxLimit, otherwise raw.
func ClampLimit(raw, defaultLimit, maxLimit int) int {
	switch {
	case raw <= 0:
		return defaultLimit
	case raw > maxLimit:
		return maxLimit
	default:
		return raw
	}
}
