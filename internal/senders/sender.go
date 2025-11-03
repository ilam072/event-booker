package senders

type NotificationSender interface {
	Send(message string, recipient string) error
}

type NotificationSenders struct {
	senders map[string]NotificationSender
}

func New(emailClient NotificationSender) NotificationSenders {
	senders := make(map[string]NotificationSender)

	senders["email"] = emailClient

	return NotificationSenders{senders: senders}
}

func (s *NotificationSenders) ForChannel(channel string) NotificationSender {
	return s.senders[channel]
}
