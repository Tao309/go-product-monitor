package models

import "time"

const MonitoredProductTable = "user_product_monitors"

type MonitoredProduct struct {
	Id            int64     `db:"id" json:"id"`
	ShopProductId string    `db:"shop_product_id" json:"shop_product_id"`
	Title         string    `db:"title" json:"title"`
	ShopCode      string    `db:"shop_code" json:"shop_code"`
	Url           string    `db:"url" json:"url"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}
