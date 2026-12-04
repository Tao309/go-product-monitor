package notifier

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"gthub.com/Tao309/go-product-monitor/internal/messenger/telegram"
	"gthub.com/Tao309/go-product-monitor/internal/messenger/vk"
	"gthub.com/Tao309/go-product-monitor/models"
)

type Notifier struct {
	VK       *vk.Client
	Telegram *telegram.Client
}

func NewNotifier() *Notifier {
	vkUserId, err := strconv.ParseInt(os.Getenv("VK_USER_ID"), 10, 64)
	if err != nil {
		log.Fatal(err)
	}

	tgChatId, err := strconv.ParseInt(os.Getenv("TELEGRAM_CHAT_ID"), 10, 64)
	if err != nil {
		log.Fatal(err)
	}

	vkClient := vk.NewClient(
		os.Getenv("VK_ACCESS_TOKEN"),
		os.Getenv("VK_API_VERSION"),
		os.Getenv("VK_API_URL"),
		vkUserId,
	)

	tgClient := telegram.NewClient(
		os.Getenv("TELEGRAM_TOKEN"),
		os.Getenv("TELEGRAM_API_URL"),
		tgChatId,
	)

	return &Notifier{
		VK:       vkClient,
		Telegram: tgClient,
	}
}

func (n *Notifier) NotifyNewProducts(products []models.Product) {
	if len(products) <= 0 {
		return
	}

	for i := 0; i < len(products); i += 10 {
		end := min(i+10, len(products))

		batchProducts := products[i:end]

		message := FormatNewProducts(batchProducts)

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()

			err := n.VK.SendMessage(message)
			if err != nil {
				log.Println("Fail send VK message to user_id:", n.VK.UserId)
			}
		}()

		go func() {
			defer wg.Done()

			err := n.Telegram.SendMessage(message)
			if err != nil {
				log.Println("Fail send Telegram message to chat_id:", n.Telegram.ChatID)
			}
		}()

		wg.Wait()

		log.Println("Отправлены уведомления по товарам:", len(products))
	}
}

func (n *Notifier) NotifyError(err error) error {
	if err == nil {
		return nil
	}

	message := formatError(err)

	err = n.VK.SendMessage(message)

	err = n.Telegram.SendMessage(message)

	return nil
}

func (n *Notifier) NotifyErrorToEmail(err error) error {
	if err == nil {
		return nil
	}

	username := os.Getenv("SMTP_USER")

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

	return n.sendEmail(message)
}
