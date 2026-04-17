package notification

import (
	"context"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"

	"github.com/maxence-charriere/status-pulse/internal/domain/port"
)

func TestLogNotifier_Send(t *testing.T) {
	logger := zaptest.NewLogger(t)
	notifier := NewLogNotifier(logger)

	tests := []struct {
		name    string
		channel string
	}{
		{"email", "email"},
		{"google_chat", "google_chat"},
		{"telegram", "telegram"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := notifier.Send(context.Background(), port.Notification{
				Channel: tt.channel,
				To:      "test@example.com",
				Subject: "Test notification",
				Body:    "This is a test",
			})
			if err != nil {
				t.Errorf("Send returned error: %v", err)
			}
		})
	}
}

// Verify LogNotifier implements port.Notifier.
var _ port.Notifier = (*LogNotifier)(nil)

func TestLogNotifier_ImplementsInterface(t *testing.T) {
	logger := zap.NewNop()
	var n port.Notifier = NewLogNotifier(logger)
	_ = n
}
