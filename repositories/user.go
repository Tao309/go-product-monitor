package repositories

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"

	"github.com/Tao309/go-product-monitor/models"
	"github.com/jmoiron/sqlx"
)

const (
	queryGetByTokenHash = `
		SELECT 
			id,
			name,
			email,
			created_at
		FROM ` + models.UserTable + `
		WHERE token_hash = ?
	`
	queryGeMonitoredProducts = `
		SELECT 
			p.id,
			p.shop_product_id,
			p.title,
			p.url,
			p.created_at,
			s.code AS shop_code
		FROM ` + models.MonitoredProductTable + ` m
		INNER JOIN ` + models.ProductTable + ` p ON m.product_id = p.id 
		INNER JOIN ` + models.ShopTable + ` s ON s.id = p.shop_id
		WHERE m.user_id = ?
		`
)

type UserRepository struct {
	DB *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) GetByTokenHash(ctx context.Context) (*models.User, error) {
	token := os.Getenv("USER_TOKEN")

	if token == "" {
		return nil, errors.New("USER_TOKEN not found in environment")
	}

	var user models.User

	hash := sha256.Sum256([]byte(token))
	hashString := hex.EncodeToString(hash[:])

	err := r.DB.GetContext(ctx, &user, queryGetByTokenHash, hashString)

	if err != nil {
		return nil, errors.New("user not found by token")
	}

	return &user, nil
}

func (r *UserRepository) GetMonitoredProducts(ctx context.Context, user *models.User) (map[string][]models.MonitoredProduct, error) {
	rows, err := r.DB.QueryxContext(ctx, queryGeMonitoredProducts, user.Id)
	if err != nil {
		return nil, err
	}

	defer func() { _ = rows.Close() }()

	var products = make(map[string][]models.MonitoredProduct)

	for rows.Next() {
		var product models.MonitoredProduct

		if err = rows.StructScan(&product); err != nil {
			return nil, err
		}

		products[product.ShopCode] = append(products[product.ShopCode], product)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}
