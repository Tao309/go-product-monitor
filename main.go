package main

import (
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"gthub.com/Tao309/go-product-monitor/bootstrap"
	"gthub.com/Tao309/go-product-monitor/scheduler"
)

func main() {
	application, err := bootstrap.Initialize()
	if err != nil {
		log.Fatal(err)
	}

	defer func() { _ = application.DB.Close() }()

	if err := scheduler.Start(application); err != nil {
		log.Println("Application failed:", err)

		if notifyErr := application.Notifier.NotifyErrorToVk(err); notifyErr != nil {
			log.Println("Failed to send error notification to VK:", notifyErr)
		}

		if notifyErr := application.Notifier.NotifyErrorToEmail(err); notifyErr != nil {
			log.Println("Failed to send error notification to email:", notifyErr)
		}

		os.Exit(1)
	}
}
