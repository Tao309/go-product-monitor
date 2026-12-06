package scheduler

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/Tao309/go-product-monitor/app"
	"github.com/Tao309/go-product-monitor/models"
)

const (
	modeOnce       = "once"
	modeContinuous = "continuous"
)

func Start(application *app.App) error {
	mode := os.Getenv("SCHEDULER_MODE")

	switch mode {
	case modeOnce:
		if err := startShopChecking(application); err != nil {
			log.Println("Shop checking failed:", err)
		}

	case modeContinuous:
		interval, err := strconv.Atoi(os.Getenv("SCHEDULER_INTERVAL"))
		if err != nil || interval <= 0 {
			return fmt.Errorf("invalid SCHEDULER_INTERVAL")
		}

		ticker := time.NewTicker(time.Duration(interval) * time.Minute)
		defer ticker.Stop()

		for {
			if err := startShopChecking(application); err != nil {
				log.Println("Shop checking failed:", err)
			}

			<-ticker.C
		}
	default:
		return fmt.Errorf("invalid SCHEDULER_MODE: %s", mode)
	}

	return nil
}

func startShopChecking(application *app.App) error {
	log.Println("> Start shop checking...")
	defer log.Println("< End shop checking")

	var checkErrors []error

	var (
		wg sync.WaitGroup
		mu sync.Mutex
	)
	wg.Add(len(application.Shops))

	for i := range application.Shops {
		shop := &application.Shops[i]

		go func() {
			defer wg.Done()

			if err := CheckNewProducts(shop, application); err != nil {
				mu.Lock()
				checkErrors = append(checkErrors, fmt.Errorf("[%s] CheckNewProducts failed: %v", shop.Code, err))
				mu.Unlock()
			}

			if err := CheckMonitoredProducts(shop, application); err != nil {
				mu.Lock()
				checkErrors = append(checkErrors, fmt.Errorf("[%s] CheckMonitoredProducts failed: %v", shop.Code, err))
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	return errors.Join(checkErrors...)
}

func shopLog(shop *models.Shop, message string, args ...any) {
	log.Printf("["+shop.Code+"] "+message, args...)
}
