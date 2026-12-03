package scheduler

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"gthub.com/Tao309/go-product-monitor/fetcher"
	"gthub.com/Tao309/go-product-monitor/models"
	"gthub.com/Tao309/go-product-monitor/parser"
	"gthub.com/Tao309/go-product-monitor/repositories"
)

type ShopConfig struct {
	Code        string
	Url         string
	ProductsUrl string
}

func Start(db *sqlx.DB) {
	interval, err := strconv.Atoi(os.Getenv("SCHEDULER_INTERVAL"))
	checkError(err)

	ticker := time.NewTicker(time.Duration(interval) * time.Minute)
	defer ticker.Stop()

	for {
		startShopChecking(db)

		<-ticker.C
	}
}

func startShopChecking(db *sqlx.DB) {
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
		checkShop(shop.Code, db)
	}

}

func checkShop(shopCode string, db *sqlx.DB) {
	log.SetPrefix("[" + shopCode + "] ")
	log.Println("> start")

	defer log.SetPrefix("")
	defer log.Println("< end")

	productRepo := repositories.NewProductRepository(db)

	bytes, err := fetcher.Fetch(os.Getenv("SHOP_01_PRODUCTS_URL"))
	checkError(err)

	parsedProducts, parsedProductsIds, err := parser.Parse(bytes)
	checkError(err)

	log.Println("parsedProducts:", len(parsedProducts))

	if len(parsedProducts) == 0 {
		log.Println("No parsed products found")
		return
	}

	if len(parsedProductsIds) == 0 {
		log.Println("No parsed products ids found")
		return
	}

	existingIDs, err := productRepo.GetExistingProductIds(parsedProductsIds)

	log.Println("existingIDs:", len(existingIDs))

	existing := make(map[string]bool)

	for _, existingID := range existingIDs {
		existing[existingID] = true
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

	log.Println("newProductsFound:", len(newProducts))

	if len(newProducts) == 0 {
		log.Println("No new products found for creating")
		return
	}

	affected, err := productRepo.CreateMany(newProducts)
	checkError(err)

	log.Println("affected:", affected)
}

func checkError(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
