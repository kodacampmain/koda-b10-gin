package dto

type Movies struct {
	Title  string   `json:"judul" form:"title"`
	Genre  []string `json:"genre" form:"genre"`
	Rating float32  `form:"rating"`
}
