package app

import (
	"github.com/jmoiron/sqlx"
	"gthub.com/Tao309/go-product-monitor/fetcher"
	appNotifier "gthub.com/Tao309/go-product-monitor/notifier"
)

type App struct {
	DB       *sqlx.DB
	Notifier *appNotifier.Notifier
	Fetcher  *fetcher.Fetcher
}
