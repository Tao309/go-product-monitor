package notifier

func (n *Notifier) sendVk(message string) error {
	if !n.VK.Enabled {
		return nil
	}

	return n.VK.SendMessage(message)
}
