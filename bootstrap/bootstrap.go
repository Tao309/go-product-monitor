package bootstrap

import (
	"gthub.com/Tao309/go-product-monitor/app"
	"gthub.com/Tao309/go-product-monitor/db"
	"gthub.com/Tao309/go-product-monitor/fetcher"
	appNotifier "gthub.com/Tao309/go-product-monitor/notifier"
)

func Initialize() (*app.App, error) {
	if err := LoadEnvironment(); err != nil {
		return nil, err
	}

	database, err := db.Connect()
	if err != nil {
		return nil, err
	}

	return &app.App{
		DB:       database,
		Notifier: appNotifier.NewNotifier(),
		Fetcher:  fetcher.NewFetcher(),
	}, nil
}
