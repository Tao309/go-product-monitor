package scheduler

import (
	"fmt"
	"time"

	"github.com/Tao309/go-product-monitor/app"
	"github.com/Tao309/go-product-monitor/models"
	"github.com/Tao309/go-product-monitor/parser"
)

func CheckMonitoredProducts(shop *models.Shop, application *app.App) error {
	if !shop.Config.ScanMonitoredProducts {
		shopLog(shop, "CheckMonitoredProducts is disabled")

		return nil
	}

	monitoredProducts, exists := application.User.MonitoredProducts[shop.Code]

	if !exists {
		shopLog(shop, "User no has Monitored Products")

		return nil
	}

	shopLog(shop, "> start Check Monitored Products")
	defer shopLog(shop, "> end Check Monitored Products")

	shopCode := shop.Code
	storeConfig, exists := application.ParserConfig.Stores[shopCode]
	if !exists {
		return fmt.Errorf("parser config not found for: %s", shopCode)
	}

	shopParser := parser.New(storeConfig)

	for _, monitoredProduct := range monitoredProducts {
		if monitoredProduct.Url == "" {
			shopLog(shop, "Empty url: %d", monitoredProduct.Id)

			continue
		}

		time.Sleep(7 * time.Second)

		html, err := application.Fetcher.Fetch(monitoredProduct.Url)
		if err != nil {
			shopLog(shop, "Fetch error: %d %w", monitoredProduct.Id, err)
			continue
		}

		parsedProduct, err := shopParser.ParseProduct(shop, html)
		if err != nil {
			shopLog(shop, "parse product error: %d %w", monitoredProduct.Id, err)
			continue
		}

		fmt.Println("parsedProduct", parsedProduct)

	}

	return nil
}
