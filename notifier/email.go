package notifier

import (
	"net/smtp"
	"os"
)

func (n *Notifier) sendEmail(message string) error {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	username := os.Getenv("SMTP_USER")
	password := os.Getenv("SMTP_PASSWORD")

	from := username
	to := os.Getenv("NOTIFY_EMAIL")

	auth := smtp.PlainAuth("", username, password, host)

	return smtp.SendMail(
		host+":"+port,
		auth,
		from,
		[]string{to},
		[]byte(message),
	)
}
