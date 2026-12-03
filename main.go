package main

import (
	"log"

	_ "github.com/go-sql-driver/mysql"
	"gthub.com/Tao309/go-product-monitor/bootstrap"
	"gthub.com/Tao309/go-product-monitor/scheduler"
)

/*
	Fetcher — загружает HTML по URL.
	Parser — извлекает информацию о товарах.
	Product — структура с данными товара.
	Storage — хранит найденные товары, чтобы определять новые.
	Scheduler — периодически проверяет страницы (если понадобится автоматизация).

*/

func main() {
	db, err := bootstrap.Initialize()
	if err != nil {
		log.Fatal(err)
	}

	defer func() { _ = db.Close() }()

	scheduler.Start(db)
}
