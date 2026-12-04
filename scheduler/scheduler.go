package scheduler

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"gthub.com/Tao309/go-product-monitor/fetcher"
	"gthub.com/Tao309/go-product-monitor/models"
	appNotifier "gthub.com/Tao309/go-product-monitor/notifier"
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

func Start(db *sqlx.DB, appNotifier *appNotifier.Notifier) {
	mode := os.Getenv("SCHEDULER_MODE")

	switch mode {
	case modeOnce:
		startShopChecking(db, appNotifier)

	case modeContinuous:
		interval, err := strconv.Atoi(os.Getenv("SCHEDULER_INTERVAL"))
		if err != nil || interval <= 0 {
			log.Fatal("Invalid SCHEDULER_INTERVAL")
		}

		ticker := time.NewTicker(time.Duration(interval) * time.Minute)
		defer ticker.Stop()

		for {
			startShopChecking(db, appNotifier)
			<-ticker.C
		}
	default:
		log.Fatal("Invalid SCHEDULER_MODE:", mode)
	}
}

func startShopChecking(db *sqlx.DB, appNotifier *appNotifier.Notifier) {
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
		checkShop(shop.Code, db, appNotifier)
	}

}

func checkShop(shopCode string, db *sqlx.DB, appNotifier *appNotifier.Notifier) {
	log.SetPrefix("[" + shopCode + "] ")
	log.Println("> start")

	defer log.SetPrefix("")
	defer log.Println("< end")

	productRepo := repositories.NewProductRepository(db)

	bytes, err := fetcher.Fetch(os.Getenv("SHOP_01_PRODUCTS_URL"))
	checkError(err)

	parsedProducts, parsedProductsIds, err := parser.Parse(bytes)
	checkError(err)

	log.Println("Parsed products:", len(parsedProducts))

	if len(parsedProducts) == 0 {
		log.Println("No parsed products found")
		return
	}

	if len(parsedProductsIds) == 0 {
		log.Println("No parsed products ids found")
		return
	}

	existingProductIDs, err := productRepo.GetExistingProductIds(parsedProductsIds)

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
		return
	}

	log.Println("New Products Found:", len(newProducts))

	affected, err := productRepo.CreateMany(newProducts)
	if err != nil {
		log.Println("Failed to save products:", err)
		return
	}

	log.Println("affected:", affected)

	if affected <= 0 {
		return
	}

	err = appNotifier.NotifyNewProducts(newProducts)
	if err != nil {
		log.Println("Failed to notify products:", err)
		return
	}
}

func checkError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
