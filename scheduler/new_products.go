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
		return nil
	}

	if len(shop.Config.NewProductsUrls) == 0 {
		shopLog(shop, "NewProductsUrl is empty")

		return nil
	}

	shopLog(shop, "start check new products")

	defer shopLog(shop, "end check new products")

	productRepo := repositories.NewProductRepository(application)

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

		shopLog(shop, "parsed products: %d", len(prsdProducts))

		if len(prsdProducts) == 0 || len(prsdProductsIds) == 0 {
			shopLog(shop, "no parsed products found")
			continue
		}

		parsedProducts = append(parsedProducts, prsdProducts...)
		parsedProductsIds = append(parsedProductsIds, prsdProductsIds...)
	}
	// < parsing

	mapProducts, err := productRepo.MapProducts(ctx, shop, parsedProductsIds)
	if err != nil {
		return fmt.Errorf("get existing products: %w", err)
	}

	shopLog(shop, "found IDs: %d", len(mapProducts))

	newParsedProducts := make([]models.ParsedProduct, 0, len(parsedProducts))
	createPool := make([]models.Product, 0, len(parsedProducts))
	updatePool := make([]models.Product, 0, len(parsedProducts))

	for _, parsedProduct := range parsedProducts {
		mapProduct, ok := mapProducts[parsedProduct.ProductId]

		poolItem := models.Product{
			ShopProductId: parsedProduct.ProductId,
			ShopId:        shop.Id,
			Title:         parsedProduct.Title,
			Image:         parsedProduct.Image,
			Url:           parsedProduct.Url,
			UserCreatedId: application.User.Id,
			MinPrice:      &parsedProduct.Price,
			MinPriceDate:  time.Now(),
		}

		// Создаём новый товар
		if !ok {
			createPool = append(createPool, poolItem)

			parsedProduct.ShopCode = shop.Code

			newParsedProducts = append(newParsedProducts, parsedProduct)
			continue
		}

		// Проверка цены товара и возможное создание новой цены для товара
		if parsedProduct.Price >= mapProduct.GetMinPrice() {
			continue
		}

		updatePool = append(updatePool, poolItem)
	}

	if len(updatePool) > 0 {
		rowsUpdateAffected, err := productRepo.UpdateProducts(repositories.ProductBatch{
			Ctx:          ctx,
			Shop:         shop,
			ProductItems: &updatePool,
			MapProducts:  mapProducts,
			NowTime:      time.Now(),
		})

		if err != nil {
			return fmt.Errorf("update products: %w", err)
		}

		if rowsUpdateAffected > 0 {
			shopLog(shop, "update products: %d", rowsUpdateAffected)
		}
	}

	if len(createPool) > 0 {
		rowsCreateAffected, err := productRepo.CreateProducts(repositories.ProductBatch{
			Ctx:          ctx,
			Shop:         shop,
			ProductItems: &createPool,
			MapProducts:  mapProducts,
			NowTime:      time.Now(),
		})

		if err != nil {
			return fmt.Errorf("create products: %w", err)
		}

		if rowsCreateAffected > 0 {
			shopLog(shop, "create products: %d", rowsCreateAffected)

			application.Notifier.NotifyNewParsedProducts(shop, newParsedProducts)
		}
	}

	return nil
}
