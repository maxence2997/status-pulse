package notification

import (
	"context"

	"go.uber.org/zap"

	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

// LogNotifier implements port.Notifier by logging notifications instead of
// actually sending them. Suitable for development and testing.
type LogNotifier struct {
	logger *zap.Logger
}

func NewLogNotifier(logger *zap.Logger) *LogNotifier {
	return &LogNotifier{logger: logger}
}

func (n *LogNotifier) Send(ctx context.Context, notif port.Notification) error {
	n.logger.Info("notification sent (log-only)",
		zap.String("channel", notif.Channel),
		zap.String("to", notif.To),
		zap.String("subject", notif.Subject),
		zap.String("body", notif.Body),
	)
	return nil
}
