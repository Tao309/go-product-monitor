package repositories

import (
	"context"

	"github.com/Tao309/go-product-monitor/models"
	"github.com/jmoiron/sqlx"
)

const (
	queryAllShops = `
		SELECT 
			id,
			code,
			domain,
			url,
			created_at
		FROM ` + models.ShopTable + `
		`
)

type ShopRepository struct {
	DB *sqlx.DB
}

func NewShopRepository(db *sqlx.DB) *ShopRepository {
	return &ShopRepository{
		DB: db,
	}
}

func (r *ShopRepository) All(ctx context.Context) ([]models.Shop, error) {
	var shops []models.Shop
	err := r.DB.SelectContext(ctx, &shops, queryAllShops)
	return shops, err
}
