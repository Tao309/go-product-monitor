package notifier

func (n *Notifier) sendTelegram(message string) error {
	if !n.Telegram.Enabled {
		return nil
	}

	return n.Telegram.SendMessage(message)
}
