package pagination

type Paginator struct {
	Page       int   `json:"page" validate:"gte=1"`
	PageSize   int   `json:"page_size" validate:"gte=1,lte=100"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
	Offset     int   `json:"-"`
	SortBy     string `json:"sort_by,omitempty"`
	SortOrder  string `json:"sort_order,omitempty"`
}

const DefaultPageSize = 20; const MaxPageSize = 100

func NewPaginator(page, pageSize int) *Paginator {
	if page < 1 { page = 1 }
	if pageSize < 1 { pageSize = DefaultPageSize }
	if pageSize > MaxPageSize { pageSize = MaxPageSize }
	return &Paginator{Page: page, PageSize: pageSize, Offset: (page - 1) * pageSize, SortBy: "created_at", SortOrder: "desc"}
}

func (p *Paginator) WithTotal(total int64) *Paginator { p.TotalItems = total; if p.PageSize > 0 { p.TotalPages = int((total + int64(p.PageSize) - 1) / int64(p.PageSize)) }; return p }
func (p *Paginator) WithSort(sortBy, sortOrder string) *Paginator { p.SortBy = sortBy; p.SortOrder = sortOrder; return p }
func IsValidSortOrder(order string) bool { return order == "asc" || order == "desc" }
func ValidateSortOrder(order string) string { if order == "asc" || order == "desc" { return order }; return "desc" }
func (p *Paginator) HasNext() bool { return p.Page < p.TotalPages }
func (p *Paginator) HasPrev() bool { return p.Page > 1 }
