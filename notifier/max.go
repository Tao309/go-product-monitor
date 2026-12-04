package notifier

func (n *Notifier) sendMax(message string) error {
	if !n.Max.Enabled {
		return nil
	}

	return n.Max.SendMessage(message)
}
