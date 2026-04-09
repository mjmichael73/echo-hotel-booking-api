// internal/pkg/pagination/pagination.go
package pagination

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// OffsetLimit returns zero-based offset and capped limit from 1-based page
func OffsetLimit(page, pageSize int) (offset, limit int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return (page - 1) * pageSize, pageSize
}

// TotalPages returns total pages given total rows and page size
func TotalPages(total int64, pageSize int) int {
	if pageSize < 1 {
		pageSize = DefaultPageSize
	}
	pages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		pages++
	}
	if pages < 1 {
		return 1
	}
	return pages
}
