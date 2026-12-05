package repositories

import (
	"github.com/Tao309/go-product-monitor/models"
	"github.com/jmoiron/sqlx"
)

const (
	queryGetAllProducts = `
		SELECT 
		    p.id,
		    p.shop_product_id,
		    p.title,
		    p.image,
		    p.url,
		    p.shop_id,
		    p.updated_at,
		    p.created_at,
		    s.id AS 'shop_id',
		    s.type AS 'shop_type',
		    s.domain AS 'shop_domain',
		    s.url AS 'shop_url',
		    s.created_at AS 'shop_created_at'
		FROM ` + models.ProductTable + ` p
		INNER JOIN ` + models.ShopTable + ` s ON s.id = p.shop_id
		WHERE s.type = ?
		ORDER BY p.created_at DESC
		LIMIT 100
		`

	queryGetProductsByShopProductId = `
		SELECT shop_product_id 
		FROM ` + models.ProductTable + ` 
		WHERE shop_product_id IN (?)
	`

	queryCreateProduct = `
    	INSERT INTO ` + models.ProductTable + ` 
			(shop_product_id, shop_id, title, user_created_id, image, url)
    	VALUES 
			(:shop_product_id, :shop_id, :title, :user_created_id, :image, :url)
		`
)

type ProductRepository struct {
	DB *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) *ProductRepository {
	return &ProductRepository{
		DB: db,
	}
}

func (r *ProductRepository) GetAll(shopCode string) ([]models.Product, error) {
	rows, err := r.DB.Queryx(queryGetAllProducts, shopCode)
	if err != nil {
		return nil, err
	}

	defer func() { _ = rows.Close() }()

	var products []models.Product

	for rows.Next() {
		var item models.ProductWithRelations

		if err = rows.StructScan(&item); err != nil {
			return nil, err
		}

		item.Product.Shop = models.Shop{
			Id:        item.ShopId,
			Code:      item.ShopType,
			Domain:    item.ShopDomain,
			Url:       item.ShopUrl,
			CreatedAt: item.ShopCreatedAt,
		}

		products = append(products, item.Product)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *ProductRepository) GetExistingShopProductIds(shopProductIds []string) ([]string, error) {
	if len(shopProductIds) == 0 {
		return []string{}, nil
	}

	var existingIDs []string

	query, args, err := sqlx.In(queryGetProductsByShopProductId, shopProductIds)

	if err != nil {
		return nil, err
	}

	query = r.DB.Rebind(query)

	err = r.DB.Select(&existingIDs, query, args...)

	return existingIDs, err
}

func (r *ProductRepository) CreateMany(products []models.Product) (int64, error) {
	if len(products) == 0 {
		return 0, nil
	}

	result, err := r.DB.NamedExec(queryCreateProduct, products)

	if err != nil {
		return 0, err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return count, nil
}
