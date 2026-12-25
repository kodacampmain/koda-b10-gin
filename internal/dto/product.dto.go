package dto

type Product struct {
	Id         string `json:"id"`
	Name       string `json:"name"`
	Price      int    `json:"price"`
	Stock      int    `json:"stock"`
	CategoryId *int   `json:"categoryId"`
	Suppliers  []int  `json:"suppliers"`
}
