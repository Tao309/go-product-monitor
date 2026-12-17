package models

import (
	"database/sql"
	"time"
)

type ParsedProduct struct {
	ProductId string
	Title     string
	ShopCode  string
	Image     sql.NullString
	Url       sql.NullString
	Price     int64
}

const ProductTable = "products"

type ProductWithRelations struct {
	Product

	ShopId        int64          `db:"shop_id"`
	ShopType      string         `db:"shop_type"`
	ShopDomain    string         `db:"shop_domain"`
	ShopUrl       sql.NullString `db:"shop_url"`
	ShopCreatedAt time.Time      `db:"shop_created_at"`
}

type Product struct {
	ID            int64          `db:"id" json:"id"`
	ShopProductID string         `db:"shop_product_id" json:"shop_product_id"`
	Title         string         `db:"title" json:"title"`
	Image         sql.NullString `db:"image" json:"image"`
	Url           sql.NullString `db:"url" json:"url"`
	UserCreatedId int64          `db:"user_created_id" json:"user_created_id"`
	UpdatedAt     time.Time      `db:"updated_at" json:"updated_at"`
	CreatedAt     time.Time      `db:"created_at" json:"created_at"`
	MinPrice      *int64         `db:"min_price" json:"min_price"`
	MinPriceDate  *time.Time     `db:"min_price_date" json:"min_price_date"`

	// > relations ids
	ShopId int64 `db:"shop_id" json:"shop_id"`
	// < relations ids

	// > relations models
	Shop Shop `json:"shop"`
	// < relations models
}

func (p *Product) GetMinPrice() int64 {
	minPrice := int64(0)

	if p.MinPrice != nil {
		minPrice = *p.MinPrice
	}

	return minPrice
}

func (p *Product) GetMinPriceDate() time.Time {
	minPriceDate := time.Time{}

	if p.MinPriceDate != nil {
		minPriceDate = *p.MinPriceDate
	}

	return minPriceDate
}
