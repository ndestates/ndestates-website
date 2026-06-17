// Package pagination provides pagination functionality for property listings.
package pagination

import (
	"math"

	"nd-estates-website/internal/dto"
)

// PaginationResult holds the paginated subset of items along with metadata.
type PaginationResult struct {
	Items        []dto.PropertyData

	Page         int

	PageSize     int

	TotalItems   int

	TotalPages   int

	HasNextPage  bool

	HasPrevPage  bool

	ShowingStart int

	ShowingEnd   int
}

// Paginate splits a slice of properties into pages and returns the requested page.
// Page numbers are 1-indexed. Invalid page numbers are automatically clamped to valid range.
func Paginate(items []dto.PropertyData, page int, pageSize int) PaginationResult {
	totalItems := len(items)

	if totalItems == 0 {
		return PaginationResult{
			Items:        []dto.PropertyData{},
			Page:         1,
			PageSize:     pageSize,
			TotalItems:   0,
			TotalPages:   0,
			HasNextPage:  false,
			HasPrevPage:  false,
			ShowingStart: 0,
			ShowingEnd:   0,
		}
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(pageSize)))

	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}

	startIdx := (page - 1) * pageSize
	endIdx := startIdx + pageSize

	if endIdx > totalItems {
		endIdx = totalItems
	}

	pageItems := items[startIdx:endIdx]

	showingStart := startIdx + 1
	showingEnd := endIdx

	return PaginationResult{
		Items:        pageItems,
		Page:         page,
		PageSize:     pageSize,
		TotalItems:   totalItems,
		TotalPages:   totalPages,
		HasNextPage:  page < totalPages,
		HasPrevPage:  page > 1,
		ShowingStart: showingStart,
		ShowingEnd:   showingEnd,
	}
}
