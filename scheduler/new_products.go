package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/Tao309/go-product-monitor/app"
	"github.com/Tao309/go-product-monitor/models"
	"github.com/Tao309/go-product-monitor/parser"
	"github.com/Tao309/go-product-monitor/repositories"
)

func CheckNewProducts(ctx context.Context, shop *models.Shop, application *app.App) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if !shop.Config.ScanNewProducts {
		shopLog(shop, "CheckNewProducts is disabled")

		return nil
	}

	if len(shop.Config.NewProductsUrls) == 0 {
		shopLog(shop, "NewProductsUrl is empty")

		return nil
	}

	shopLog(shop, "> start Scan New Products")

	defer shopLog(shop, "< end Scan New Products")

	productRepo := repositories.NewProductRepository(application.DB)

	parsedProducts := make([]models.ParsedProduct, 0)
	parsedProductsIds := make([]string, 0)

	for i, url := range shop.Config.NewProductsUrls {
		if i > 0 {
			defer time.Sleep(5 * time.Second)
		}

		html, err := application.Fetcher.Fetch(ctx, url)
		if err != nil {
			shopLog(shop, "fetch products: %w", err.Error())
			continue
		}

		// > parsing
		shopCode := shop.Code
		storeConfig, exists := application.ParserConfig.Stores[shopCode]
		if !exists {
			shopLog(shop, "parser config not found for: %s", shopCode)
			continue
		}

		shopParser := parser.New(storeConfig)

		prsdProducts, prsdProductsIds, err := shopParser.ParseProducts(shop, html)
		if err != nil {
			shopLog(shop, "parse products: %w", err)
			continue
		}

		shopLog(shop, "Parsed products: %d", len(prsdProducts))

		if len(prsdProducts) == 0 || len(prsdProductsIds) == 0 {
			shopLog(shop, "No parsed products found")
			continue
		}

		parsedProducts = append(parsedProducts, prsdProducts...)
		parsedProductsIds = append(parsedProductsIds, prsdProductsIds...)
	}
	// < parsing

	existingProductIDs, err := productRepo.ExistingShopProductIds(shop, ctx, parsedProductsIds)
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
				MinPrice:      parsedProduct.Price,
				MinPriceDate:  time.Now(),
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

	affected, err := productRepo.CreateMany(ctx, shop, application.User.Id, newProducts)
	if err != nil {
		return fmt.Errorf("save products: %w", err)
	}

	shopLog(shop, "Products added: %d", affected)

	if affected > 0 {
		application.Notifier.NotifyNewParsedProducts(shop, newParsedProducts)
	}

	return nil
}
