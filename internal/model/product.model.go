package model

type Product struct {
	Id         string `db:"id"`
	Name       string `db:"name"`
	Price      int    `db:"price"`
	Stock      int    `db:"stock"`
	CategoryId *int   `db:"category_id"`
}
