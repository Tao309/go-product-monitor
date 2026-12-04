package scheduler

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"gthub.com/Tao309/go-product-monitor/app"
	"gthub.com/Tao309/go-product-monitor/models"
	"gthub.com/Tao309/go-product-monitor/parser"
	"gthub.com/Tao309/go-product-monitor/repositories"
)

type ShopConfig struct {
	Code        string
	Url         string
	ProductsUrl string
}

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

	shops := map[string]ShopConfig{
		"shop_01": {
			Code:        os.Getenv("SHOP_01_CODE"),
			Url:         os.Getenv("SHOP_01_URL"),
			ProductsUrl: os.Getenv("SHOP_01_PRODUCTS_URL"),
		},
	}

	for _, shop := range shops {
		if err := checkShop(shop.Code, application); err != nil {
			log.Printf("[%s] Shop checking failed: %v", shop.Code, err)
			return err
		}
	}

	return nil
}

func checkShop(shopCode string, application *app.App) error {
	log.SetPrefix("[" + shopCode + "] ")
	log.Println("> start")

	defer log.SetPrefix("")
	defer log.Println("< end")

	productRepo := repositories.NewProductRepository(application.DB)

	bytes, err := application.Fetcher.Fetch(os.Getenv("SHOP_01_PRODUCTS_URL"))
	if err != nil {
		return fmt.Errorf("fetch products: %w", err)
	}

	parsedProducts, parsedProductsIds, err := parser.Parse(bytes)
	if err != nil {
		return fmt.Errorf("parse products: %w", err)
	}

	log.Println("Parsed products:", len(parsedProducts))

	if len(parsedProducts) == 0 {
		log.Println("No parsed products found")
		return nil
	}

	if len(parsedProductsIds) == 0 {
		log.Println("No parsed products ids found")
		return nil
	}

	existingProductIDs, err := productRepo.GetExistingProductIds(parsedProductsIds)
	if err != nil {
		return fmt.Errorf("get existing products: %w", err)
	}

	log.Println("Existing IDs:", len(existingProductIDs))

	existing := make(map[string]bool)

	for _, existingProductID := range existingProductIDs {
		existing[existingProductID] = true
	}

	var newProducts []models.Product

	for _, parsedProduct := range parsedProducts {
		if !existing[parsedProduct.ProductId] {
			newProducts = append(newProducts, models.Product{
				ProductId: parsedProduct.ProductId,
				Name:      parsedProduct.Name,
				ShopCode:  shopCode,
				Image:     parsedProduct.Image,
				Url:       parsedProduct.Url,
				Price:     parsedProduct.Price,
			})
		}
	}

	if len(newProducts) == 0 {
		log.Println("No new products found for creating")
		return nil
	}

	log.Println("New Products Found:", len(newProducts))

	affected, err := productRepo.CreateMany(newProducts)
	if err != nil {
		return fmt.Errorf("save products: %w", err)
	}

	log.Println("affected:", affected)

	if affected > 0 {
		err = application.Notifier.NotifyNewProducts(newProducts)
		if err != nil {
			return fmt.Errorf("notify new products: %w", err)
		}
	}

	return nil
}

func checkError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
