package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/Tao309/go-product-monitor/app"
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := bootstrap.Initialize(ctx)
	if err != nil {
		log.Println("Initialization failed:", err)
		return exitCodeError
	}
	defer application.DB.Close()

	if err := scheduler.Start(ctx, application); err != nil {
		if errors.Is(err, context.Canceled) {
			log.Println("Application stopped gracefully")
			return exitCodeSuccess
		}

		log.Println("Application failed:", err)
		notifyRuntimeError(application, err)
		return exitCodeError
	}

	log.Println("Application success closed")
	return exitCodeSuccess
}

func notifyRuntimeError(application *app.App, err error) {
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()

		if notifyErr := application.Notifier.NotifyError(err); notifyErr != nil {
			log.Println("Failed to send error notification to VK/Telegram/Max:", notifyErr)
		}
	}()

	go func() {
		defer wg.Done()

		if notifyErr := application.Notifier.NotifyErrorToEmail(err); notifyErr != nil {
			log.Println("Failed to send error notification to email:", notifyErr)
		}
	}()

	wg.Wait()
}
