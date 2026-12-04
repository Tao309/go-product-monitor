package notifier

import (
	"fmt"
	"strings"
	"time"

	"gthub.com/Tao309/go-product-monitor/models"
)

func FormatNewProducts(products []models.Product) string {
	var message strings.Builder

	message.WriteString(fmt.Sprintf("Появились новые товары: %d\n\n", len(products)))

	for _, batchProduct := range products {
		message.WriteString("\n━━━━━━━━━━━━━━\n\n")
		message.WriteString(fmt.Sprintf(
			"📦 %s\n"+
				"🏪 Магазин: %s\n"+
				"💰 Цена: %.2f ₽\n"+
				"🔗 Ссылка: %s\n",
			batchProduct.Name,
			batchProduct.ShopCode,
			batchProduct.Price,
			batchProduct.Url,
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
