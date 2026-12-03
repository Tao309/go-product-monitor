package models

import "time"

type ParsedProduct struct {
	ProductId string
	Name      string
	Image     string
	Url       string
	Price     float64
}

type Product struct {
	Id        int64     `db:"id" json:"id"`
	ProductId string    `db:"product_id" json:"product_id"`
	Name      string    `db:"name" json:"name"`
	ShopCode  string    `db:"shop_code" json:"shop_code"`
	Image     string    `db:"image" json:"image"`
	Url       string    `db:"url" json:"url"`
	Price     float64   `db:"price" json:"price"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}
