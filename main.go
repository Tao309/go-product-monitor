package main

import (
	"log"
	"os"
	"sync"

	"github.com/Tao309/go-product-monitor/bootstrap"
	"github.com/Tao309/go-product-monitor/scheduler"
	_ "github.com/go-sql-driver/mysql"
)

const exitCodeSuccess = 0
const exitCodeError = 1

func main() {
	os.Exit(run())
}

func run() int {
	application, err := bootstrap.Initialize()
	if err != nil {
		log.Fatal(err)
	}

	defer application.DB.Close()

	if err := scheduler.Start(application); err != nil {
		log.Println("Application failed:", err)

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()

			if notifyErr := application.Notifier.NotifyError(err); notifyErr != nil {
				log.Println("Failed to send error notification to VK:", notifyErr)
			}
		}()

		go func() {
			defer wg.Done()

			if notifyErr := application.Notifier.NotifyErrorToEmail(err); notifyErr != nil {
				log.Println("Failed to send error notification to email:", notifyErr)
			}
		}()

		wg.Wait()

		return exitCodeError
	}

	return exitCodeSuccess
}
