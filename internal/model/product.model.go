package model

type Product struct {
	Id         string `db:"id" json:"id"`
	Name       string `db:"name" json:"name"`
	Price      int    `db:"price" json:"price"`
	Stock      int    `db:"stock" json:"stock"`
	CategoryId *int   `db:"category_id" json:"categoryId"`
}
