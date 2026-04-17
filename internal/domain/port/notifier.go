package port

import "context"

// Notification represents a message to be sent through a notification channel.
type Notification struct {
	Channel string // email, google_chat, telegram
	To      string // email address or channel identifier
	Subject string
	Body    string
}

// Notifier sends notifications through a specific channel.
type Notifier interface {
	Send(ctx context.Context, n Notification) error
}
