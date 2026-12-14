package repositories

import (
	"context"
	"time"

	"github.com/Tao309/go-product-monitor/models"
	"github.com/jmoiron/sqlx"
)

const (
	queryProductsByShopProductId = `
	SELECT shop_product_id 
	FROM ` + models.ProductTable + ` 
	WHERE shop_id = ? AND shop_product_id IN (?)
`

	queryMapProducts = `
SELECT id, shop_product_id, min_price
FROM products p
WHERE shop_id = ? AND shop_product_id IN (?)`

	queryCreateProduct = `
INSERT INTO ` + models.ProductTable + ` 
	(shop_product_id, shop_id, title, user_created_id, image, url, is_parsed, min_price, min_price_date)
VALUES 
	(:shop_product_id, :shop_id, :title, :user_created_id, :image, :url, true, :min_price, :min_price_date)
`

	queryCreateProductPrices = `
INSERT INTO product_prices (product_id, user_id, price, date)
VALUES (:product_id, :user_id, :price, :date)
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

func (r *ProductRepository) ExistingShopProductIds(shop *models.Shop, ctx context.Context, shopProductIds []string) ([]string, error) {
	if len(shopProductIds) == 0 {
		return []string{}, nil
	}

	var existingIDs []string

	query, args, err := sqlx.In(queryProductsByShopProductId, shop.Id, shopProductIds)

	if err != nil {
		return nil, err
	}

	query = r.DB.Rebind(query)

	err = r.DB.SelectContext(ctx, &existingIDs, query, args...)

	return existingIDs, err
}

func (r *ProductRepository) CreateMany(ctx context.Context, shop *models.Shop, userId int64, products []models.Product) (int64, error) {
	if len(products) == 0 {
		return 0, nil
	}

	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	shopProductIds := make([]string, 0, len(products))

	for _, product := range products {
		shopProductIds = append(shopProductIds, product.ShopProductId)
	}

	result, err := r.DB.NamedExecContext(ctx, queryCreateProduct, products)

	if err != nil {
		return 0, err
	}

	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	mapProducts, err := r.MapProducts(ctx, shop, shopProductIds)

	if err != nil {
		return 0, err
	}

	productPriceItems := make([]models.ProductPrice, 0, len(products))

	for _, product := range products {
		MapProduct, exists := mapProducts[product.ShopProductId]

		if !exists {
			continue
		}

		productPriceItems = append(productPriceItems, models.ProductPrice{
			ProductID: MapProduct.ID,
			Price:     product.MinPrice,
			UserID:    userId,
			Date:      time.Now(),
		})
	}

	_, err = r.DB.NamedExecContext(ctx, queryCreateProductPrices, productPriceItems)

	if err != nil {
		return 0, err
	}

	return count, tx.Commit()
}

// MapProducts маппинг товаров по ключ shopProductId и значению models.Product
func (r *ProductRepository) MapProducts(ctx context.Context, shop *models.Shop, productIds []string) (models.MapProduct, error) {
	if len(productIds) == 0 {
		return models.MapProduct{}, nil
	}

	query, args, err := sqlx.In(queryMapProducts, shop.Id, productIds)

	if err != nil {
		return nil, err
	}

	query = r.DB.Rebind(query)

	var products []models.Product
	err = r.DB.SelectContext(ctx, &products, query, args...)
	if err != nil {
		return nil, err
	}

	result := make(models.MapProduct, len(productIds))

	for _, product := range products {
		result[product.ShopProductId] = product
	}

	return result, err
}
