package notifier

func (n *Notifier) sendVk(message string) error {
	return n.VK.SendMessage(message)
}
