package scheduler

import (
	"fmt"

	"github.com/Tao309/go-product-monitor/app"
	"github.com/Tao309/go-product-monitor/models"
	"github.com/Tao309/go-product-monitor/parser"
	"github.com/Tao309/go-product-monitor/repositories"
)

func CheckNewProducts(shop *models.Shop, application *app.App) error {
	if !shop.Config.ScanNewProducts {
		shopLog(shop, "CheckNewProducts is disabled")

		return nil
	}

	if shop.Config.NewProductsUrl == "" {
		shopLog(shop, "NewProductsUrl is empty")

		return nil
	}

	shopLog(shop, "> start Scan New Products")

	defer shopLog(shop, "> end Scan New Products")

	productRepo := repositories.NewProductRepository(application.DB)

	html, err := application.Fetcher.Fetch(shop.Config.NewProductsUrl)
	if err != nil {
		return fmt.Errorf("fetch products: %w", err)
	}

	// > parsing
	shopCode := shop.Code
	storeConfig, exists := application.ParserConfig.Stores[shopCode]
	if !exists {
		return fmt.Errorf("parser config not found for: %s", shopCode)
	}

	shopParser := parser.New(storeConfig)

	parsedProducts, parsedProductsIds, err := shopParser.ParseProducts(shop, html)
	if err != nil {
		return fmt.Errorf("parse products: %w", err)
	}

	shopLog(shop, "Parsed products: %d", len(parsedProducts))

	if len(parsedProducts) == 0 || len(parsedProductsIds) == 0 {
		shopLog(shop, "No parsed products found")
		return nil
	}
	// < parsing

	existingProductIDs, err := productRepo.GetExistingShopProductIds(parsedProductsIds)
	if err != nil {
		return fmt.Errorf("get existing products: %w", err)
	}

	shopLog(shop, "Existing IDs: %d", len(existingProductIDs))

	existing := make(map[string]bool)

	for _, existingProductID := range existingProductIDs {
		existing[existingProductID] = true
	}

	var newProducts []models.Product
	var newParsedProducts []models.ParsedProduct

	for _, parsedProduct := range parsedProducts {
		if !existing[parsedProduct.ProductId] {
			newProducts = append(newProducts, models.Product{
				ShopProductId: parsedProduct.ProductId,
				ShopId:        shop.Id,
				Title:         parsedProduct.Title,
				Image:         parsedProduct.Image,
				Url:           parsedProduct.Url,
				UserCreatedId: application.User.Id,
			})

			parsedProduct.ShopCode = shop.Code

			newParsedProducts = append(newParsedProducts, parsedProduct)
		}
	}

	if len(newProducts) == 0 {
		shopLog(shop, "No new products found for creating")
		return nil
	}

	shopLog(shop, "New Products Found: %d", len(newProducts))

	affected, err := productRepo.CreateMany(newProducts)
	if err != nil {
		return fmt.Errorf("save products: %w", err)
	}

	shopLog(shop, "Products added: %d", affected)

	if affected > 0 {
		application.Notifier.NotifyNewParsedProducts(shop, newParsedProducts)
	}

	return nil
}
