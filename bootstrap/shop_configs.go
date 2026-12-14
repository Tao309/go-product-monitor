package bootstrap

import (
	"fmt"
	"os"
	"strings"

	"github.com/Tao309/go-product-monitor/models"
)

func LoadShopConfigs() map[string]models.ShopConfig {
	config := make(map[string]models.ShopConfig)

	for i := 1; i < 3; i++ {
		prefix := fmt.Sprintf("SHOP_%02d", i)

		code := os.Getenv(prefix + "_CODE")
		if code == "" {
			continue
		}

		config[code] = models.ShopConfig{
			Code:            code,
			Url:             os.Getenv(prefix + "_URL"),
			ScanNewProducts: os.Getenv(prefix+"_SCAN_NEW_PRODUCTS") == "1",
			NewProductsUrls: strings.Split(os.Getenv(prefix+"_NEW_PRODUCTS_URL"), "|"),
		}
	}

	return config
}
