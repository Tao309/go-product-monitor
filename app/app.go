package app

import (
	"github.com/Tao309/go-product-monitor/fetcher"
	"github.com/Tao309/go-product-monitor/models"
	appNotifier "github.com/Tao309/go-product-monitor/notifier"
	"github.com/jmoiron/sqlx"
)

type App struct {
	DB       *sqlx.DB
	Notifier *appNotifier.Notifier
	Fetcher  *fetcher.Fetcher
	Shops    []models.Shop
	User     *models.User
}
