package notifier

import (
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"

	"gthub.com/Tao309/go-product-monitor/internal/messenger/vk"
	"gthub.com/Tao309/go-product-monitor/models"
)

type Notifier struct {
	VK *vk.Client
}

func NewNotifier() *Notifier {
	groupId, err := strconv.Atoi(os.Getenv("VK_GROUP_ID"))
	if err != nil {
		log.Fatal(err)
	}

	userId, err := strconv.ParseInt(os.Getenv("VK_USER_ID"), 10, 64)
	if err != nil {
		log.Fatal(err)
	}

	vkClient := vk.NewClient(
		groupId,
		os.Getenv("VK_ACCESS_TOKEN"),
		os.Getenv("VK_API_VERSION"),
		os.Getenv("VK_API_URL"),
		userId,
	)

	return &Notifier{
		VK: vkClient,
	}
}

func (n *Notifier) NotifyNewProducts(products []models.Product) error {
	if len(products) <= 0 {
		return nil
	}

	for i := 0; i < len(products); i += 10 {
		end := min(i+10, len(products))

		batchProducts := products[i:end]

		var message strings.Builder

		message.WriteString(fmt.Sprintf("Появились новые товары: %d\n\n", len(batchProducts)))

		for _, batchProduct := range batchProducts {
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

		err := n.VK.SendMessage(message.String())
		if err != nil {
			log.Println("Failed to send message:", err)
			return err
		}

		log.Println("Отправлено сообщение о новых товарах:", len(products))
	}

	return nil
}

func (n *Notifier) NotifyErrorToVk(err error) error {
	if err == nil {
		return nil
	}

	message := fmt.Sprintf(
		"🚨 Ошибка приложения product-monitor!\n\n"+
			"Время: %s\n"+
			"Ошибка: %s",
		time.Now().Format("02.01.2006 15:04:05"),
		err.Error(),
	)

	return n.VK.SendMessage(message)
}

func (n *Notifier) NotifyErrorToEmail(err error) error {
	if err == nil {
		return nil
	}

	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	username := os.Getenv("SMTP_USER")
	password := os.Getenv("SMTP_PASSWORD")

	from := username
	to := os.Getenv("NOTIFY_EMAIL")

	message := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: Product Monitor: Application Error\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=UTF-8\r\n"+
			"\r\n"+
			"Application error!\n\n"+
			"Time: %s\n"+
			"Error: %s\n",
		from,
		to,
		time.Now().Format("02.01.2006 15:04:05"),
		err.Error(),
	)

	auth := smtp.PlainAuth("", username, password, host)

	return smtp.SendMail(
		host+":"+port,
		auth,
		from,
		[]string{to},
		[]byte(message),
	)
}
