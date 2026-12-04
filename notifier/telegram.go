package notifier

func (n *Notifier) sendTelegram(message string) error {
	return n.Telegram.SendMessage(message)
}
