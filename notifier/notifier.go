package notifier

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	maxClient "github.com/Tao309/go-product-monitor/internal/messenger/max"
	"github.com/Tao309/go-product-monitor/internal/messenger/telegram"
	"github.com/Tao309/go-product-monitor/internal/messenger/vk"
	"github.com/Tao309/go-product-monitor/models"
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

func (n *Notifier) NotifyNewParsedProducts(shop *models.Shop, products []models.ParsedProduct) {
	if len(products) <= 0 {
		return
	}

	for i := 0; i < len(products); i += 10 {
		end := min(i+10, len(products))

		batchParsedProducts := products[i:end]

		message := FormatNewParsedProducts(shop, batchParsedProducts)

		var wg sync.WaitGroup
		wg.Add(3)

		go func() {
			defer wg.Done()

			err := n.sendVk(message)
			if err != nil {
				shopLog(shop, "Fail send VK message to user_id: %d:", n.VK.UserId)
			}
		}()

		go func() {
			defer wg.Done()

			err := n.sendTelegram(message)
			if err != nil {
				shopLog(shop, "Fail send Telegram message to chat_id: %d:", n.Telegram.ChatID)
			}
		}()

		go func() {
			defer wg.Done()

			err := n.sendMax(message)
			if err != nil {
				shopLog(shop, "Fail send Max message to user_id: %d:", n.Max.UserID)
			}
		}()

		wg.Wait()

		shopLog(shop, "Отправлены уведомления по товарам: %d:", len(products))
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

func shopLog(shop *models.Shop, message string, args ...any) {
	log.Printf("["+shop.Code+"] "+message, args...)
}
