package dto

type PaginationMeta struct {
	Next      string
	Prev      string
	TotalData int
	TotalPage int
	// CurrentPage int
}

// page {sp.page || 1} of {totalPage}
