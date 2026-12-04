package main

import (
	"log"

	_ "github.com/go-sql-driver/mysql"
	"gthub.com/Tao309/go-product-monitor/bootstrap"
	"gthub.com/Tao309/go-product-monitor/scheduler"
)

func main() {
	db, appNotifier, err := bootstrap.Initialize()
	if err != nil {
		log.Fatal(err)
	}

	defer func() { _ = db.Close() }()

	scheduler.Start(db, appNotifier)
}
