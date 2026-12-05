package repositories

import (
	"github.com/Tao309/go-product-monitor/models"
	"github.com/jmoiron/sqlx"
)

const (
	queryGetAllShops = `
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

func (r *ShopRepository) GetAll() ([]models.Shop, error) {
	rows, err := r.DB.Queryx(queryGetAllShops)
	if err != nil {
		return nil, err
	}

	defer func() { _ = rows.Close() }()

	var shops []models.Shop

	err = r.DB.Select(&shops, queryGetAllShops)

	return shops, err

}
