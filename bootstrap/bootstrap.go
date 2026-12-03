package bootstrap

import (
	"github.com/jmoiron/sqlx"
	"gthub.com/Tao309/go-product-monitor/db"
)

func Initialize() (*sqlx.DB, error) {
	if err := LoadEnvironment(); err != nil {
		return nil, err
	}

	database, err := db.Connect()
	if err != nil {
		return nil, err
	}

	return database, nil
}
