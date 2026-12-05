package notifier

import (
	"fmt"
	"strings"
	"time"

	"github.com/Tao309/go-product-monitor/models"
)

func FormatNewParsedProducts(shop *models.Shop, products []models.ParsedProduct) string {
	var message strings.Builder

	message.WriteString(fmt.Sprintf("Появились новые товары на %s: %d\n\n", shop.Code, len(products)))

	for _, batchProduct := range products {
		message.WriteString("\n━━━━━━━━━━━━━━\n\n")
		message.WriteString(fmt.Sprintf(
			"📦 %s\n"+
				"🏪 Магазин: %s\n"+
				"💰 Цена: %.2f ₽\n"+
				"🔗 %s\n",
			batchProduct.Title,
			batchProduct.ShopCode,
			batchProduct.Price,
			batchProduct.Url.String,
		))
	}

	return message.String()
}

func formatError(err error) string {
	return fmt.Sprintf(
		"🚨 Ошибка приложения product-monitor!\n\n"+
			"Время: %s\n"+
			"Ошибка: %s",
		time.Now().Format("02.01.2006 15:04:05"),
		err.Error(),
	)
}
