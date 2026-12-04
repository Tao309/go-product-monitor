package notifier

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	maxClient "gthub.com/Tao309/go-product-monitor/internal/messenger/max"
	"gthub.com/Tao309/go-product-monitor/internal/messenger/telegram"
	"gthub.com/Tao309/go-product-monitor/internal/messenger/vk"
	"gthub.com/Tao309/go-product-monitor/models"
)

type Notifier struct {
	VK       *vk.Client
	Telegram *telegram.Client
	Max      *maxClient.Client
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

	maxUserId, err := strconv.ParseInt(os.Getenv("MAX_USER_ID"), 10, 64)
	if err != nil {
		log.Fatal(err)
	}

	vkEnabled, err := strconv.ParseBool(os.Getenv("VK_ENABLED"))
	if err != nil {
		log.Fatal(err)
	}

	tgEnabled, err := strconv.ParseBool(os.Getenv("TELEGRAM_ENABLED"))
	if err != nil {
		log.Fatal(err)
	}

	maxEnabled, err := strconv.ParseBool(os.Getenv("MAX_ENABLED"))
	if err != nil {
		log.Fatal(err)
	}

	return &Notifier{
		VK: vk.NewClient(
			vkEnabled,
			os.Getenv("VK_ACCESS_TOKEN"),
			os.Getenv("VK_API_VERSION"),
			os.Getenv("VK_API_URL"),
			vkUserId,
		),
		Telegram: telegram.NewClient(
			tgEnabled,
			os.Getenv("TELEGRAM_TOKEN"),
			os.Getenv("TELEGRAM_API_URL"),
			tgChatId,
		),
		Max: maxClient.NewClient(
			maxEnabled,
			os.Getenv("MAX_ACCESS_TOKEN"),
			os.Getenv("MAX_API_URL"),
			maxUserId,
		),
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
		wg.Add(3)

		go func() {
			defer wg.Done()

			err := n.sendVk(message)
			if err != nil {
				log.Println("Fail send VK message to user_id:", n.VK.UserId)
			}
		}()

		go func() {
			defer wg.Done()

			err := n.sendTelegram(message)
			if err != nil {
				log.Println("Fail send Telegram message to chat_id:", n.Telegram.ChatID)
			}
		}()

		go func() {
			defer wg.Done()

			err := n.sendMax(message)
			if err != nil {
				log.Println("Fail send Max message to user_id:", n.Max.UserID)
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

	var wg sync.WaitGroup
	wg.Add(3)

	go func() {
		defer wg.Done()

		_ = n.sendVk(message)
	}()

	go func() {
		defer wg.Done()

		_ = n.sendTelegram(message)
	}()

	go func() {
		defer wg.Done()

		_ = n.sendMax(message)
	}()

	wg.Wait()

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
