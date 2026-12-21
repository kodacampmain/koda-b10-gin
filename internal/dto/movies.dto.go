package dto

type Movies struct {
	Title  string   `json:"judul" form:"title" binding:"required,min=5"`
	Genre  []string `json:"genre" form:"genre"`
	Rating float32  `form:"rating" binding:"gte=0,lte=10"`
	// Pagination PaginationMeta `json:"pageInfo"`
}
