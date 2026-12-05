package bootstrap

import (
	"github.com/Tao309/go-product-monitor/app"
	"github.com/Tao309/go-product-monitor/db"
	"github.com/Tao309/go-product-monitor/fetcher"
	appNotifier "github.com/Tao309/go-product-monitor/notifier"
	"github.com/Tao309/go-product-monitor/repositories"
)

func Initialize() (*app.App, error) {
	if err := LoadEnvironment(); err != nil {
		return nil, err
	}

	database, err := db.Connect()
	if err != nil {
		return nil, err
	}

	shopConfigs := LoadShopConfigs()

	shops, err := repositories.NewShopRepository(database).GetAll()
	if err != nil {
		return nil, err
	}

	for i, shop := range shops {
		if shopConfig, ok := shopConfigs[shop.Code]; ok {
			shops[i].Config = shopConfig
		}
	}

	userRepo := repositories.NewUserRepository(database)

	user, err := userRepo.GetByTokenHash()
	if err != nil {
		return nil, err
	}

	return &app.App{
		DB:       database,
		Notifier: appNotifier.NewNotifier(),
		Fetcher:  fetcher.NewFetcher(),
		Shops:    shops,
		User:     user,
	}, nil
}
