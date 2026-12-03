package repositories

import (
	"log"

	"github.com/jmoiron/sqlx"
	"gthub.com/Tao309/go-product-monitor/models"
)

type ProductRepository struct {
	DB *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) *ProductRepository {
	return &ProductRepository{
		DB: db,
	}
}

func (r *ProductRepository) GetAll() ([]models.Product, error) {
	rows, err := r.DB.Queryx("SELECT * FROM products")
	if err != nil {
		log.Fatal(err)
	}

	defer func() { _ = rows.Close() }()

	var products []models.Product

	for rows.Next() {
		var product models.Product

		if err := rows.StructScan(&product); err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	return products, nil
}

func (r *ProductRepository) GetExistingProductIds(productIds []string) ([]string, error) {
	var existingIDs []string

	query, args, err := sqlx.In("SELECT product_id FROM products WHERE product_id IN (?)", productIds)

	if err != nil {
		return nil, err
	}

	query = r.DB.Rebind(query)

	err = r.DB.Select(&existingIDs, query, args...)

	return existingIDs, err
}

func (r *ProductRepository) CreateMany(products []models.Product) (affected int64, error error) {
	if len(products) == 0 {
		return 0, nil
	}

	query := `
        INSERT INTO products (product_id, name, shop_code, image, price, url)
        VALUES (:product_id, :name, :shop_code, :image, :price, :url)
    `

	result, err := r.DB.NamedExec(query, products)

	if err != nil {
		return 0, err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return count, nil
}
