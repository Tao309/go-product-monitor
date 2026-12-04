package bootstrap

import (
	"github.com/jmoiron/sqlx"
	"gthub.com/Tao309/go-product-monitor/db"
	appNotifier "gthub.com/Tao309/go-product-monitor/notifier"
)

func Initialize() (*sqlx.DB, *appNotifier.Notifier, error) {
	if err := LoadEnvironment(); err != nil {
		return nil, nil, err
	}

	database, err := db.Connect()
	if err != nil {
		return nil, nil, err
	}

	return database, appNotifier.NewNotifier(), nil
}
