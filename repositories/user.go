package repositories

import (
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
)

type UserRepository struct {
	DB *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) GetByTokenHash() (*models.User, error) {
	token := os.Getenv("USER_TOKEN")

	if token == "" {
		return nil, errors.New("username not found in environment")
	}

	var user models.User

	hash := sha256.Sum256([]byte(os.Getenv("USER_TOKEN")))
	hashString := hex.EncodeToString(hash[:])

	err := r.DB.Get(&user, queryGetByTokenHash, hashString)

	if err != nil {
		return nil, errors.New("user not found by token")
	}

	return &user, err
}
